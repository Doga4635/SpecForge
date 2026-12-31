package config

import (
	"log/slog"
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	got, err := load(func(string) (string, bool) { return "", false })
	want := Config{Environment: "development", Address: "127.0.0.1:8080", LogLevel: slog.LevelInfo}
	if err != nil || got != want {
		t.Fatalf("load = %+v, %v, want %+v", got, err, want)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("HTTP_HOST", "::1")
	t.Setenv("HTTP_ALLOW_NON_LOOPBACK", "false")
	t.Setenv("HTTP_PORT", "65535")
	t.Setenv("LOG_LEVEL", "debug")
	got, err := Load()
	want := Config{Environment: "test", Address: "[::1]:65535", LogLevel: slog.LevelDebug}
	if err != nil || got != want {
		t.Fatalf("Load = %+v, %v, want %+v", got, err, want)
	}
}

func TestLoadInvalid(t *testing.T) {
	for key, values := range map[string][]string{
		"APP_ENV":                 {"", "unknown"},
		"HTTP_ALLOW_NON_LOOPBACK": {"", "1", "yes", "True", " false", "info-secret"},
		"HTTP_PORT":               {"", "0", "-1", "65536", "80.1", " 80", "abc"},
		"HTTP_HOST":               {"", "0.0.0.0", "::", "192.0.2.1", "::1%en0", "localhost:90", "http://localhost", "localhost\n"},
		"LOG_LEVEL":               {"", "trace", "info-secret"},
	} {
		for _, value := range values {
			t.Run(key+"="+value, func(t *testing.T) {
				_, err := load(func(name string) (string, bool) { return value, name == key })
				if err == nil || !strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "info-secret") {
					t.Fatalf("expected safe error naming %s, got %v", key, err)
				}
			})
		}
	}
}

func TestBindingPolicy(t *testing.T) {
	for _, tc := range []struct{ host, allow, want string }{
		{"localhost", "false", "127.0.0.1:8080"},
		{"127.0.0.2", "true", "127.0.0.2:8080"},
		{"::1", "true", "[::1]:8080"},
		{"0.0.0.0", "false", ""},
		{"0.0.0.0", "true", "0.0.0.0:8080"},
		{"::", "true", ""},
		{"192.0.2.1", "true", ""},
		{"0.0.0.0:80", "true", ""},
		{"::1%en0", "true", ""},
		{"example.com", "true", ""},
	} {
		t.Run(tc.host+"/"+tc.allow, func(t *testing.T) {
			env := map[string]string{"APP_ENV": "production", "HTTP_HOST": tc.host, "HTTP_ALLOW_NON_LOOPBACK": tc.allow}
			got, err := load(func(k string) (string, bool) { v, ok := env[k]; return v, ok })
			if tc.want == "" {
				if err == nil || !strings.Contains(err.Error(), "HTTP_HOST") {
					t.Fatalf("expected host validation failure, got %v", err)
				}
				return
			}
			if err != nil || got.Address != tc.want {
				t.Fatalf("address = %q, error = %v, want %q", got.Address, err, tc.want)
			}
		})
	}
}
