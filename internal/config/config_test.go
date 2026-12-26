package config

import (
	"log/slog"
	"net/netip"
	"reflect"
	"strings"
	"testing"
	"time"
)

func lookupIn(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want Config
	}{
		{
			name: "defaults",
			want: Config{
				Addr:            ":8080",
				LogLevel:        slog.LevelInfo,
				ShutdownTimeout: 8 * time.Second,
				DBPath:          "data/pplexam.db",
				ContentDir:      "content",
				CookieSecure:    true,
			},
		},
		{
			name: "everything set",
			env: map[string]string{
				"ADDR":             "127.0.0.1:9000",
				"LOG_LEVEL":        "debug",
				"SHUTDOWN_TIMEOUT": "3s",
				"DB_PATH":          "/data/app.db",
				"CONTENT_DIR":      "/content",
				"COOKIE_SECURE":    "false",
				"SIGNUP_ENABLED":   "true",
				"TRUSTED_PROXIES":  "172.18.0.0/16, ::1/128",
			},
			want: Config{
				Addr:            "127.0.0.1:9000",
				LogLevel:        slog.LevelDebug,
				ShutdownTimeout: 3 * time.Second,
				DBPath:          "/data/app.db",
				ContentDir:      "/content",
				CookieSecure:    false,
				SignupEnabled:   true,
				TrustedProxies:  []netip.Prefix{netip.MustParsePrefix("172.18.0.0/16"), netip.MustParsePrefix("::1/128")},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(lookupIn(tt.env))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadReportsEveryError(t *testing.T) {
	invalid := map[string]string{
		"ADDR":             "8080",
		"LOG_LEVEL":        "loud",
		"SHUTDOWN_TIMEOUT": "-1s",
		"DB_PATH":          "",
		"CONTENT_DIR":      "",
		"COOKIE_SECURE":    "maybe",
		"SIGNUP_ENABLED":   "maybe",
		"TRUSTED_PROXIES":  "caddy",
	}
	_, err := Load(lookupIn(invalid))
	if err == nil {
		t.Fatal("Load() error = nil, want an error")
	}
	for key := range invalid {
		if !strings.Contains(err.Error(), key+": ") {
			t.Errorf("error %q does not mention %s", err, key)
		}
	}
}
