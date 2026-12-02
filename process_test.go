package xray

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetAccessLogPathRejectsMalformedLogTypes(t *testing.T) {
	binDir := t.TempDir()
	t.Setenv("XUI_BIN_FOLDER", binDir)

	tests := []struct {
		name      string
		config    string
		wantPath  string
		wantError bool
	}{
		{name: "missing log config", config: `{}`, wantPath: ""},
		{name: "valid path", config: `{"log":{"access":"/tmp/access.log"}}`, wantPath: "/tmp/access.log"},
		{name: "log is array", config: `{"log":[]}`, wantError: true},
		{name: "access is not string", config: `{"log":{"access":1}}`, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(binDir, "config.json"), []byte(tt.config), 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}

			got, err := GetAccessLogPath()
			if (err != nil) != tt.wantError {
				t.Fatalf("GetAccessLogPath() error = %v, wantError %v", err, tt.wantError)
			}
			if got != tt.wantPath {
				t.Fatalf("GetAccessLogPath() = %q, want %q", got, tt.wantPath)
			}
		})
	}
}
