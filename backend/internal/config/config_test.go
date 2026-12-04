package config

import "testing"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"DATABASE_URL", "BBB_URL", "FETCH_CMD", "USER_AGENT", "CONTACT_EMAIL",
		"LISTEN_ADDR", "PUBLIC_URL", "WEB_DIR", "SESSION_SECRET",
		"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "ADMIN_EMAILS",
		"VAPID_PUBLIC", "VAPID_PRIVATE", "VAPID_SUBJECT",
		"POLL_INTERVAL", "POLL_HOURS", "SCHOOL_TZ", "SIGNUP_HOSTS_EXTRA",
	} {
		t.Setenv(k, "")
	}
}

func TestLoadUserAgent(t *testing.T) {
	cases := []struct {
		name    string
		ua      string
		contact string
		want    string
	}{
		{
			name: "default without contact",
			want: "BBBWatch/1.0",
		},
		{
			name:    "default with contact",
			contact: "user@example.org",
			want:    "BBBWatch/1.0 (+user@example.org)",
		},
		{
			name:    "explicit overrides contact",
			ua:      "CustomAgent/2.0",
			contact: "user@example.org",
			want:    "CustomAgent/2.0",
		},
		{
			name: "whitespace trims",
			ua:   "  CustomAgent/2.0  ",
			want: "CustomAgent/2.0",
		},
		{
			name:    "whitespace-only falls back to default",
			ua:      "   ",
			contact: "user@example.org",
			want:    "BBBWatch/1.0 (+user@example.org)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("USER_AGENT", tc.ua)
			t.Setenv("CONTACT_EMAIL", tc.contact)

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.UserAgent != tc.want {
				t.Errorf("UserAgent = %q, want %q", cfg.UserAgent, tc.want)
			}
		})
	}
}

func TestLoadFetchCmd(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.FetchCmd != "" {
		t.Errorf("default FetchCmd = %q, want empty", cfg.FetchCmd)
	}

	t.Setenv("FETCH_CMD", "  cat /tmp/page.html  ")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.FetchCmd != "cat /tmp/page.html" {
		t.Errorf("FetchCmd = %q, want %q", cfg.FetchCmd, "cat /tmp/page.html")
	}
}
