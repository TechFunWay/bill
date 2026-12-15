package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"smallgo/server/config"
	"smallgo/server/database"
	"smallgo/server/sysconfig"

	"github.com/gin-gonic/gin"
)

func TestDualEntryIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	db, err := database.InitDB(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	if err := sysconfig.InitDefaultConfigs(db); err != nil {
		t.Fatal(err)
	}
	secret, err := sysconfig.GetConfig(db, "jwt_secret", 0)
	if err != nil || secret == "" {
		t.Fatalf("jwt secret: %v", err)
	}
	for _, name := range []string{"direct", "gateway"} {
		web := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Join(web, "assets"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(web, "index.html"), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	prefix := "/app/techfunway-bill"
	direct := NewRouter(config.Config{CORSOrigin: "*", Port: 8907, WebDir: filepath.Join(dir, "direct")}, db, secret)
	gateway := NewRouter(config.Config{CORSOrigin: "*", Port: 8907, FnOSApp: true, GatewayPrefix: prefix, GatewayWebDir: filepath.Join(dir, "gateway"), WebDir: filepath.Join(dir, "gateway")}, db, secret)
	var directHandler http.Handler = stripGatewayHeaders(direct)

	cases := []struct {
		name   string
		router http.Handler
		path   string
		status int
	}{
		{"direct health", directHandler, "/api/health", 200},
		{"direct fnos login absent", directHandler, "/api/auth/fnos/login", 404},
		{"direct trampoline absent", directHandler, "/fnos-entry.html", 404},
		{"direct gateway prefix rejected", directHandler, prefix + "/api/health", 404},
		{"direct unknown api", directHandler, "/api/not-registered", 404},
		{"direct frontend", directHandler, "/", 200},
		{"gateway bare api rejected", gateway, "/api/health", 404},
		{"gateway health", gateway, prefix + "/api/health", 200},
		{"gateway fnos requires identity", gateway, prefix + "/api/auth/fnos/identity", 401},
		{"gateway unknown api", gateway, prefix + "/api/not-registered", 404},
		{"gateway bare root rejected", gateway, "/", 404},
		{"gateway frontend", gateway, prefix + "/", 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", w.Code, tc.status, w.Body.String())
			}
		})
	}
}

func TestStripGatewayHeaders(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range []string{"X-Trim-Userid", "X-Trim-Username", "X-Trim-Isadmin", "X-Trim-Custom", "X-Forwarded-For", "X-Real-IP", "Forwarded"} {
			if r.Header.Get(name) != "" {
				t.Errorf("%s was not stripped", name)
			}
		}
		if r.Header.Get("X-Keep") != "yes" {
			t.Error("ordinary header removed")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, name := range []string{"X-Trim-Userid", "X-Trim-Username", "X-Trim-Isadmin", "X-Trim-Custom", "X-Forwarded-For", "X-Real-IP", "Forwarded"} {
		req.Header.Set(name, "forged")
	}
	req.Header.Set("X-Keep", "yes")
	stripGatewayHeaders(next).ServeHTTP(httptest.NewRecorder(), req)
}

// 直连端口上伪造来源 IP 头不能换限流桶：剥头后 ClientIP 回到 RemoteAddr。
func TestDirectClientIPAndRateLimitIgnoreForwardedHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	probe := gin.New()
	probe.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "192.0.2.10:54321"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	req.Header.Set("X-Real-IP", "203.0.113.9")
	req.Header.Set("Forwarded", "for=203.0.113.9")
	rec := httptest.NewRecorder()
	stripGatewayHeaders(probe).ServeHTTP(rec, req)
	if got := rec.Body.String(); got != "192.0.2.10" {
		t.Fatalf("ClientIP after stripping = %q, want RemoteAddr IP 192.0.2.10", got)
	}

	// 同一真实来源换一组伪造 XFF，仍然共用同一个公开接口限流桶。
	_, db, dir := setupTestRouter(t)
	secret, err := sysconfig.GetConfig(db, "jwt_secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	router := stripGatewayHeaders(NewRouter(config.Config{
		CORSOrigin: "*",
		RateLimit:  1,
		UploadDir:  filepath.Join(dir, "uploads"),
	}, db, secret))
	send := func(xff string) int {
		r := httptest.NewRequest(http.MethodGet, "/api/qrcode?content=hello", nil)
		r.RemoteAddr = "192.0.2.10:54321"
		r.Header.Set("X-Forwarded-For", xff)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w.Code
	}
	if got := send("203.0.113.1"); got != http.StatusOK {
		t.Fatalf("first request with spoofed XFF = %d, want 200", got)
	}
	if got := send("203.0.113.2"); got != http.StatusTooManyRequests {
		t.Fatalf("second request with a different spoofed XFF = %d, want 429 (must share RemoteAddr bucket)", got)
	}
}
