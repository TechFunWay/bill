package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"smallgo/server/apps"
	"smallgo/server/audit"
	"smallgo/server/config"
	"smallgo/server/database"
	"smallgo/server/logger"
	"smallgo/server/middleware"
	"smallgo/server/response"
	"smallgo/server/scheduler"
	"smallgo/server/security"
	"smallgo/server/sysconfig"
	"smallgo/server/upload"
	"smallgo/server/usage"
	"smallgo/server/user"
	"smallgo/server/version"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// processStartedAt marks this process launch so the frontend can tell
// "this run" from "after a restart" when deciding to re-show the support
// dialog (same behaviour as the lottery app).
var processStartedAt = time.Now()

func Start() {
	cfg := config.C

	if cfg.ShowHelp {
		config.PrintHelp()
		os.Exit(0)
	}

	if cfg.ShowVersion {
		version.PrintVersion()
		os.Exit(0)
	}

	if cfg.ResetAdminPassword {
		db, err := database.InitDB(cfg.DBPath)
		if err != nil {
			fmt.Printf("Failed to connect database: %v\n", err)
			os.Exit(1)
		}
		defer database.CloseDB(db)

		if err := user.ResetAdminPassword(db); err != nil {
			fmt.Printf("Failed to reset admin password: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if cfg.LogMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := logger.Init(cfg.LogDir, cfg.LogRetentionDays); err != nil {
		fmt.Printf("Failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	db, err := database.InitDB(cfg.DBPath)
	if err != nil {
		fmt.Printf("Failed to connect database: %v\n", err)
		os.Exit(1)
	}
	defer database.CloseDB(db)

	if err := database.AutoMigrate(db); err != nil {
		fmt.Printf("Failed to migrate database: %v\n", err)
		os.Exit(1)
	}

	if err := database.RunUpgrades(db, version.Version, database.Upgrades); err != nil {
		fmt.Printf("Failed to run upgrades: %v\n", err)
		os.Exit(1)
	}

	if err := apps.MigrateAll(db); err != nil {
		fmt.Printf("Failed to run app migrations: %v\n", err)
		os.Exit(1)
	}

	if err := sysconfig.InitDefaultConfigs(db); err != nil {
		fmt.Printf("Failed to init default configs: %v\n", err)
		os.Exit(1)
	}

	logger.SetRetentionFunc(func() int {
		val, err := sysconfig.GetConfig(db, "log_retention_days", 0)
		if err != nil || val == "" {
			return cfg.LogRetentionDays
		}
		if days, err := strconv.Atoi(val); err == nil {
			return days
		}
		return cfg.LogRetentionDays
	})

	jwtSecret, err := sysconfig.GetConfig(db, "jwt_secret", 0)
	if err != nil || jwtSecret == "" {
		fmt.Println("Failed to get JWT secret")
		os.Exit(1)
	}

	// 直连与网关分别构建路由和前端，鉴权边界完全分离。
	directCfg := cfg
	directCfg.FnOSApp = false
	directCfg.GatewaySocket = ""
	directCfg.GatewayPrefix = ""
	directCfg.GatewayWebDir = ""
	directRouter := NewRouter(directCfg, db, jwtSecret)

	var gatewayRouter *gin.Engine
	if cfg.FnOSApp {
		gatewayCfg := cfg
		if gatewayCfg.GatewayWebDir == "" {
			gatewayCfg.GatewayWebDir = gatewayCfg.WebDir
		}
		gatewayCfg.WebDir = gatewayCfg.GatewayWebDir
		gatewayRouter = NewRouter(gatewayCfg, db, jwtSecret)
	}

	// Anonymous usage statistics: daily device heartbeat plus donate_support
	// events. Set DISABLE_STATS=true to opt out entirely.
	usage.Init(cfg.DataDir)
	usage.Start()
	defer usage.Stop()

	// Start background jobs registered by the framework or apps.
	sched := scheduler.Start()
	defer sched.Stop()

	logger.Info("========================================")
	logger.Info("  %s %s", version.AppName, version.Version)
	logger.Info("========================================")
	// 启动信息必须**看得见**：用户双击 / 直接运行二进制时，如果窗口里一个字都没有，
	// 会以为程序没启动、反复双击（2026-12-02 Windows 用户实测反馈）。
	// 这里在「没开 -log-console」时，把这段关键信息额外打到终端；Docker 与飞牛
	// 也照样有输出，不影响文件日志。
	if !cfg.LogConsole {
		fmt.Printf("========================================\n")
		fmt.Printf("  %s %s\n", version.AppName, version.Version)
		fmt.Printf("========================================\n")
		fmt.Printf("  Data Dir:    %s\n", cfg.DataDir)
		fmt.Printf("  Web Dir:     %s\n", cfg.WebDir)
		fmt.Printf("  访问地址:    http://localhost:%d\n", cfg.Port)
		fmt.Printf("========================================\n")
		fmt.Printf("服务已启动，请用浏览器打开上面的地址。关闭本窗口即停止服务。\n")
	}
	logger.Info("  Data Dir:    %s", cfg.DataDir)
	logger.Info("  Database:    %s", cfg.DBPath)
	logger.Info("  Web Dir:     %s", cfg.WebDir)
	logger.Info("  Upload Dir:  %s", cfg.UploadDir)
	logger.Info("  Access URL:  http://localhost:%d", cfg.Port)
	if cfg.FnOSApp {
		logger.Info("  Gateway:     %s", cfg.GatewayPrefix)
		logger.Info("  Socket:      %s", cfg.GatewaySocket)
	}
	if cfg.RateLimit > 0 {
		logger.Info("  Rate Limit:  %d req/min per IP", cfg.RateLimit)
	}
	logger.Info("========================================")

	listeners, err := listen(cfg)
	if err != nil {
		logger.Error("Failed to listen: %v", err)
		return
	}
	for _, binding := range listeners {
		defer binding.Listener.Close()
	}
	if cfg.FnOSApp {
		defer os.Remove(cfg.GatewaySocket)
	}

	servers := make([]*http.Server, 0, len(listeners))
	for _, binding := range listeners {
		var handler http.Handler = directRouter
		if binding.IsFnOSGateway {
			handler = gatewayRouter
		} else {
			handler = stripGatewayHeaders(handler)
		}
		srv := newHTTPServer(handler, binding.IsFnOSGateway)
		servers = append(servers, srv)
		go func(server *http.Server, listener net.Listener) {
			if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
				logger.Error("Server error: %v", err)
			}
		}(srv, binding.Listener)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, srv := range servers {
		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("Server forced to shutdown: %v", err)
		}
	}

	apps.ShutdownAll()

	logger.Info("Server exited")
}

type listenerBinding struct {
	Listener      net.Listener
	IsFnOSGateway bool
}

func newHTTPServer(handler http.Handler, fnOSGateway bool) *http.Server {
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if fnOSGateway {
		srv.ConnContext = func(ctx context.Context, _ net.Conn) context.Context {
			return user.MarkFnOSGateway(ctx)
		}
	}
	return srv
}

// defaultTCPListenHosts 返回默认直连端口允许监听的 IPv4 地址：本机回环
// 127.0.0.1 + 各网卡上的局域网 IPv4（RFC1918 私有地址、链路本地地址、
// 100.64.0.0/10 运营商级共享地址）。
//
// 飞牛应用中心审核指出：net.Listen("tcp", ":端口") 在 Linux 上会绑到 IPv6
// 全地址 [::]:端口（双栈），设备带公网 IPv6 时端口直接暴露。所以默认不用
// 通配地址、也不监听任何 IPv6 地址，只绑上述具体地址；需要放宽范围时由
// 调用方通过 -host 显式指定；其中 0.0.0.0 不走这条受限路径，按原来的
// net.Listen("tcp", "0.0.0.0:端口") 双栈监听（含 IPv6，公网可达）。
func defaultTCPListenHosts() []string {
	hosts := []string{"127.0.0.1"}
	seen := map[string]bool{"127.0.0.1": true}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return hosts
	}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip4 := ipnet.IP.To4()
		if ip4 == nil || !isLANIPv4(ip4) {
			continue
		}
		s := ip4.String()
		if seen[s] {
			continue
		}
		seen[s] = true
		hosts = append(hosts, s)
	}
	sort.Strings(hosts[1:])
	return hosts
}

// isLANIPv4 判断一个 IPv4 地址是否属于对局域网可见的范围：回环、私有地址、
// 链路本地地址与 100.64.0.0/10（运营商级 NAT 共享地址）。公网 IPv4 不算，
// 避免把直连端口暴露到公网地址上。
func isLANIPv4(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	if ip4.IsLoopback() || ip4.IsPrivate() || ip4.IsLinkLocalUnicast() {
		return true
	}
	return ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127
}

func listen(cfg config.Config) ([]listenerBinding, error) {
	listeners := make([]listenerBinding, 0, 3)
	closeListeners := func() {
		for _, l := range listeners {
			l.Listener.Close()
		}
	}
	port := strconv.Itoa(cfg.Port)
	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		// 默认：只绑本机回环 + 局域网 IPv4，不监听 IPv6 全地址。
		for _, h := range defaultTCPListenHosts() {
			addr := net.JoinHostPort(h, port)
			l, err := net.Listen("tcp4", addr)
			if err != nil {
				closeListeners()
				return nil, fmt.Errorf("listen on %s: %w", addr, err)
			}
			listeners = append(listeners, listenerBinding{Listener: l})
		}
	} else {
		// 显式监听地址按原样处理：填 0.0.0.0 时 Go 在 Linux 上仍会建 IPv6 双栈监听
		// （[::]:端口，IPv4 也能连），这就是用户要的「公网 IPv6 可达」开关；
		// 不要用 :: 来表达全部地址。
		l, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			return nil, err
		}
		listeners = append(listeners, listenerBinding{Listener: l})
	}
	if !cfg.FnOSApp {
		return listeners, nil
	}
	if cfg.GatewaySocket == "" {
		closeListeners()
		return nil, fmt.Errorf("-fnos-app requires -gateway-socket")
	}
	if !strings.HasPrefix(cfg.GatewayPrefix, "/app/") {
		closeListeners()
		return nil, fmt.Errorf("-gateway-prefix must begin with /app/")
	}
	if err := os.MkdirAll(filepath.Dir(cfg.GatewaySocket), 0755); err != nil {
		closeListeners()
		return nil, fmt.Errorf("create gateway socket directory: %w", err)
	}
	if err := os.Remove(cfg.GatewaySocket); err != nil && !os.IsNotExist(err) {
		closeListeners()
		return nil, fmt.Errorf("remove stale gateway socket: %w", err)
	}
	socketListener, err := net.Listen("unix", cfg.GatewaySocket)
	if err != nil {
		closeListeners()
		return nil, fmt.Errorf("listen on gateway socket: %w", err)
	}
	return append(listeners, listenerBinding{Listener: socketListener, IsFnOSGateway: true}), nil
}

// stripGatewayHeaders 防止客户端伪造飞牛身份，所有直连请求都先剥掉网关头。
func stripGatewayHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name := range r.Header {
			lower := strings.ToLower(name)
			// 网关头只在网关 socket 上可信；来源 IP 头（XFF / X-Real-IP / Forwarded）
			// 在直连端口可被任意伪造，剥掉后限流才能按真实来源计数。
			if strings.HasPrefix(lower, "x-trim-") || lower == "x-forwarded-for" ||
				lower == "x-real-ip" || lower == "forwarded" {
				delete(r.Header, name)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// NewRouter builds the full API router (all middleware, routes and registered
// apps) without starting an HTTP listener. Start uses it in production; tests
// use it to exercise the API against an in-memory database.
func NewRouter(cfg config.Config, db *gorm.DB, jwtSecret string) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.CORSOrigin))
	r.Use(middleware.LimitJSONBody(1 << 20))

	appGroup := r.Group("")
	if cfg.FnOSApp {
		appGroup = r.Group(strings.TrimSuffix(cfg.GatewayPrefix, "/"))
	}
	api := appGroup.Group("/api")

	api.GET("/version", func(c *gin.Context) {
		data := version.GetVersion()
		data["startedAt"] = processStartedAt.Format(time.RFC3339)
		response.Success(c, data)
	})

	// Liveness/readiness probe for Docker, NAS health checks, uptime monitors.
	api.GET("/health", func(c *gin.Context) {
		response.Success(c, gin.H{
			"status":  "ok",
			"version": version.Version,
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// Rate limiter for public endpoints
	var publicLimiter gin.HandlerFunc
	if cfg.RateLimit > 0 {
		rl := middleware.NewRateLimiter(cfg.RateLimit, 1*time.Minute)
		publicLimiter = middleware.LimitRequests(rl)
	} else {
		publicLimiter = middleware.LimitRequests(nil)
	}

	// Auth route groups shared by all features.
	publicGroup := api.Group("", publicLimiter)
	optionalAuthGroup := api.Group("")
	optionalAuthGroup.Use(middleware.OptionalAuth(jwtSecret, db))
	authGroup := api.Group("")
	authGroup.Use(middleware.RequireAuth(jwtSecret, db))

	// Donate support counter: a logged-in user taps "已支持" after scanning
	// the payment QR code; one anonymous device-level event is reported. No
	// user data leaves the instance.
	authGroup.POST("/donate/support", func(c *gin.Context) {
		if !usage.SendEvent("donate_support") {
			response.Error(c, http.StatusBadGateway, response.CodeInternalError, "支持计数发送失败，请稍后再试")
			return
		}
		response.Success(c, gin.H{"ok": true})
	})
	adminGroup := api.Group("")
	adminGroup.Use(middleware.RequireAuth(jwtSecret, db))
	adminGroup.Use(middleware.RequireAdmin())

	// Config: public read is rate-limited; user config read & write require
	// auth; system config read & metadata require admin.
	sysconfig.RegisterRoutes(publicGroup, authGroup, adminGroup, db)

	// Security questions: forgot-password flow is public (rate limited); managing
	// one's own questions requires auth.
	security.RegisterRoutes(publicGroup, authGroup, db)

	// File upload requires authentication; uploaded content is still readable by
	// URL so it can be embedded in public pages.
	authGroup.POST("/upload", upload.HandleUpload(cfg.UploadDir))
	appGroup.GET("/uploads/*filepath", upload.ServeUpload(cfg.UploadDir))

	user.RegisterRoutes(publicGroup, optionalAuthGroup, authGroup, adminGroup, db, cfg.GatewayPrefix)
	if cfg.FnOSApp {
		user.RegisterFnOSRoutes(publicGroup, db, cfg.GatewayPrefix)
	}

	// Admin operation log (browse + CSV export).
	audit.RegisterRoutes(adminGroup, db)

	// Register apps from the registry (includes the qrcode example app).
	apps.SetupAll(publicGroup, db)
	apps.SetupProtectedAll(authGroup, adminGroup, db)

	if cfg.WebDir != "" {
		appGroup.Static("/assets", cfg.WebDir+"/assets")
		appGroup.StaticFile("/favicon.ico", cfg.WebDir+"/favicon.ico")
		appGroup.StaticFile("/favicon.svg", cfg.WebDir+"/favicon.svg")
		appGroup.StaticFile("/favicon-16.png", cfg.WebDir+"/favicon-16.png")
		appGroup.StaticFile("/favicon-32.png", cfg.WebDir+"/favicon-32.png")
		appGroup.StaticFile("/favicon-192.png", cfg.WebDir+"/favicon-192.png")
		appGroup.StaticFile("/favicon-512.png", cfg.WebDir+"/favicon-512.png")
		appGroup.StaticFile("/apple-touch-icon.png", cfg.WebDir+"/apple-touch-icon.png")
		appGroup.GET("/manifest.webmanifest", func(c *gin.Context) {
			c.Header("Content-Type", "application/manifest+json")
			c.File(cfg.WebDir + "/manifest.webmanifest")
		})
		// Gateway trampoline: served on the gateway prefix with the real
		// service port injected, it exchanges the fnOS gateway session for a
		// one-time ticket and sends the browser to the plain TCP listener.
		if cfg.FnOSApp {
			appGroup.GET("/fnos-entry.html", func(c *gin.Context) {
				data, err := os.ReadFile(filepath.Join(cfg.WebDir, "fnos-entry.html"))
				if err != nil {
					c.String(http.StatusNotFound, "未找到飞牛登录跳板页")
					return
				}
				page := strings.ReplaceAll(string(data), "__APP_PORT__", strconv.Itoa(cfg.Port))
				c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(page))
			})
		}
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			prefix := strings.TrimSuffix(cfg.GatewayPrefix, "/")
			// API 与入口边界未知路径一律 404，不能回落成 SPA。
			if path == "/api" || strings.HasPrefix(path, "/api/") {
				c.Status(http.StatusNotFound)
				return
			}
			if cfg.FnOSApp && (path == prefix+"/api" || strings.HasPrefix(path, prefix+"/api/")) {
				c.Status(http.StatusNotFound)
				return
			}
			if !cfg.FnOSApp && (path == "/app" || strings.HasPrefix(path, "/app/") || path == "/fnos-entry.html") {
				c.Status(http.StatusNotFound)
				return
			}
			if cfg.FnOSApp && path != prefix && !strings.HasPrefix(path, prefix+"/") {
				c.Status(http.StatusNotFound)
				return
			}
			if !cfg.FnOSApp || c.Request.URL.Path == strings.TrimSuffix(cfg.GatewayPrefix, "/") || strings.HasPrefix(c.Request.URL.Path, strings.TrimSuffix(cfg.GatewayPrefix, "/")+"/") {
				// 网关域上把标志注入入口 HTML：前端据此跳过 Authorization 头
				//（飞牛接入层会把它当成自己的会话令牌拦掉），会话改走服务端
				// 种下的 HttpOnly Cookie。SPA 外壳绝不缓存，否则升级后旧包还在
				// 跟网关说话，飞牛登录又会坏。
				c.Header("Cache-Control", "no-store")
				if user.IsFnOSGatewayRequest(c.Request) {
					data, err := os.ReadFile(cfg.WebDir + "/index.html")
					if err != nil {
						c.String(http.StatusNotFound, "未找到前端入口")
						return
					}
					flag := []byte("<script>window.__FNOS_GATEWAY__=true</script>")
					html := string(data)
					if idx := strings.Index(strings.ToLower(html), "<head>"); idx >= 0 {
						insert := idx + len("<head>")
						html = html[:insert] + string(flag) + html[insert:]
					} else {
						html = string(flag) + html
					}
					c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
					return
				}
				c.File(cfg.WebDir + "/index.html")
				return
			}
			c.Status(http.StatusNotFound)
		})
	}

	return r
}
