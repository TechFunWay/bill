package server

import (
	"net"
	"os"
	"testing"

	"smallgo/server/config"
)

// 飞牛应用中心审核指出 IPv6 全地址监听的暴露风险。默认监听必须只剩本机回环
// 与局域网 IPv4 地址，绝不能出现 0.0.0.0 / :: 这类未指定地址。
func TestDefaultListenScopeIsLANIPv4Only(t *testing.T) {
	hosts := defaultTCPListenHosts()
	if len(hosts) == 0 || hosts[0] != "127.0.0.1" {
		t.Fatalf("default hosts must start with loopback, got %v", hosts)
	}
	for _, h := range hosts {
		ip := net.ParseIP(h)
		if ip == nil || ip.To4() == nil || ip.IsUnspecified() || !isLANIPv4(ip) {
			t.Fatalf("default host %q is not a restricted LAN IPv4 address", h)
		}
	}
	for _, h := range []string{"0.0.0.0", "::", "8.8.8.8", "2408:826a::1"} {
		if isLANIPv4(net.ParseIP(h)) {
			t.Fatalf("isLANIPv4(%s) = true, want false", h)
		}
	}
}

func TestListenDefaultBindsOnlyLANIPv4(t *testing.T) {
	probe, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()

	listeners, err := listen(config.Config{Port: port})
	if err != nil {
		t.Fatalf("listen default: %v", err)
	}
	defer func() {
		for _, l := range listeners {
			l.Listener.Close()
		}
	}()
	hosts := defaultTCPListenHosts()
	if len(listeners) != len(hosts) {
		t.Fatalf("listener count %d, want %d (%v)", len(listeners), len(hosts), hosts)
	}
	for _, l := range listeners {
		addr, ok := l.Listener.Addr().(*net.TCPAddr)
		if !ok {
			t.Fatalf("non-TCP listener %T", l.Listener.Addr())
		}
		if addr.Port != port {
			t.Fatalf("listener port %d, want %d", addr.Port, port)
		}
		if addr.IP.To4() == nil || addr.IP.IsUnspecified() || !isLANIPv4(addr.IP) {
			t.Fatalf("listener %s is not a restricted LAN IPv4 address", addr)
		}
	}
}

func TestListenExplicitHostIsHonored(t *testing.T) {
	listeners, err := listen(config.Config{Port: 0, Host: "127.0.0.1"})
	if err != nil {
		t.Fatalf("listen host: %v", err)
	}
	defer func() {
		for _, l := range listeners {
			l.Listener.Close()
		}
	}()
	if len(listeners) != 1 {
		t.Fatalf("explicit host listeners = %d, want 1", len(listeners))
	}
	if addr := listeners[0].Listener.Addr().(*net.TCPAddr); !addr.IP.Equal(net.ParseIP("127.0.0.1")) {
		t.Fatalf("listen address = %v, want 127.0.0.1", addr)
	}
}

// 0.0.0.0 是「全部地址（含 IPv6）」开关：显式传入时恢复原 net.Listen("tcp", …)
// 的双栈监听，不能被当成默认的受限口径或 IPv4-only。
func TestListenZeroHostRestoresDualStack(t *testing.T) {
	listeners, err := listen(config.Config{Port: 0, Host: "0.0.0.0"})
	if err != nil {
		t.Fatalf("listen 0.0.0.0: %v", err)
	}
	defer func() {
		for _, l := range listeners {
			l.Listener.Close()
		}
	}()
	if len(listeners) != 1 {
		t.Fatalf("0.0.0.0 listeners = %d, want 1", len(listeners))
	}
	addr, ok := listeners[0].Listener.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.IsUnspecified() || addr.IP.To4() != nil {
		t.Fatalf("0.0.0.0 should bind IPv6 dual-stack wildcard, got %v", listeners[0].Listener.Addr())
	}
}

// fnOS 网关模式在默认受限 IPv4 监听之外还要建立 Unix Socket 网关入口。
func TestListenFnOSGatewayAddsUnixSocket(t *testing.T) {
	socketFile, err := os.CreateTemp("/tmp", "bill-fnos-")
	if err != nil {
		t.Fatal(err)
	}
	socket := socketFile.Name()
	socketFile.Close()
	if err := os.Remove(socket); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(socket)
	listeners, err := listen(config.Config{Port: 0, Host: "127.0.0.1", FnOSApp: true, GatewaySocket: socket, GatewayPrefix: "/app/techfunway-bill"})
	if err != nil {
		t.Fatalf("listen fnos: %v", err)
	}
	defer func() {
		for _, l := range listeners {
			l.Listener.Close()
		}
	}()
	if len(listeners) != 2 {
		t.Fatalf("fnos listeners = %d, want TCP + unix socket", len(listeners))
	}
	last := listeners[1]
	if !last.IsFnOSGateway || last.Listener.Addr().Network() != "unix" {
		t.Fatalf("last listener is not the fnOS gateway socket: %v", last.Listener.Addr())
	}
	if addr, ok := listeners[0].Listener.Addr().(*net.TCPAddr); !ok || !addr.IP.Equal(net.ParseIP("127.0.0.1")) {
		t.Fatalf("direct listener = %v, want 127.0.0.1", listeners[0].Listener.Addr())
	}
}
