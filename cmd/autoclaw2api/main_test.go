package main

import (
	"os"
	"path/filepath"
	"testing"

	"autoclaw2api/internal/config"
)

func TestStartupListenIsTemporary(t *testing.T) {
	const original = "127.0.0.1:9042"
	const override = "[::1]:9043"
	path := filepath.Join(t.TempDir(), "config.json")
	const fixture = `{"listen":"127.0.0.1:9042"}`
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatal(err)
	}
	mgr, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"", "  "} {
		if got := startupConfig(mgr, arg).Listen; got != original {
			t.Errorf("空参数 %q 不应覆盖配置文件，实际监听地址 %q", arg, got)
		}
	}
	cfg := startupConfig(mgr, " "+override+" ")
	if cfg.Listen != override || cfg.ListenPort() != "9043" {
		t.Errorf("临时监听地址未生效: %q", cfg.Listen)
	}
	if got := mgr.Get().Listen; got != original {
		t.Errorf("临时监听地址不应覆盖配置管理器: %q", got)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != fixture {
		t.Errorf("临时监听地址不应重写配置文件: %v", err)
	}
	if _, err := mgr.Update(func(c *config.Config) error {
		c.LogLevel = "debug"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Get().Listen; got != original {
		t.Errorf("保存其他设置后，临时监听地址不应持久化: %q", got)
	}
}
