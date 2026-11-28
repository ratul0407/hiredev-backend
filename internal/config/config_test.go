package config

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr string // empty means no error expected
	}{
		{
			name: "valid config",
			cfg:  Config{DatabaseUrl: "postgres://localhost/test", Port: "8080"},
		},
		{
			name:    "missing database URL",
			cfg:     Config{Port: "8080"},
			wantErr: "missing required env var: DATABASE_URL",
		},
		{
			name:    "missing port",
			cfg:     Config{DatabaseUrl: "postgres://localhost/test"},
			wantErr: "missing required env var: PORT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.validate()

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantErr)
			}
			if err.Error() != tt.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestValidateAllMissing(t *testing.T) {
	cfg := Config{}
	if err := cfg.validate(); err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_KEY", "hello")

	if got := GetEnv("TEST_KEY"); got != "hello" {
		t.Errorf("GetEnv() = %q, want %q", got, "hello")
	}
}

func TestGetEmpty(t *testing.T) {
	t.Setenv("TEST_KEY", "")
	if got := GetEnv("TEST_KEY"); got != "" {
		t.Errorf("GetEnv() = %q, want empty string", got)
	}
}
