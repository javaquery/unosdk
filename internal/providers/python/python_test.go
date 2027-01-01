package python

import (
	"context"
	"strings"
	"testing"
)

func TestPythonProvider_Name(t *testing.T) {
	provider := NewPythonProvider()
	if got := provider.Name(); got != "python" {
		t.Errorf("Name() = %v, want %v", got, "python")
	}
}

func TestPythonProvider_DisplayName(t *testing.T) {
	provider := NewPythonProvider()
	if got := provider.DisplayName(); got != "Python" {
		t.Errorf("DisplayName() = %v, want %v", got, "Python")
	}
}

func TestPythonProvider_GetVersions(t *testing.T) {
	provider := NewPythonProvider()
	ctx := context.Background()
	
	versions, err := provider.GetVersions(ctx)
	if err != nil {
		t.Fatalf("GetVersions() error = %v", err)
	}
	
	if len(versions) == 0 {
		t.Error("GetVersions() returned empty list")
	}
	
	for _, want := range []string{"3.15.3", "3.14.3", "3.13.12", "3.12.13", "3.11.15"} {
		found := false
		for _, v := range versions {
			if v == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("GetVersions() should contain version %s", want)
		}
	}
}

func TestPythonProvider_GetLatestVersion(t *testing.T) {
	provider := NewPythonProvider()
	ctx := context.Background()
	
	version, err := provider.GetLatestVersion(ctx)
	if err != nil {
		t.Fatalf("GetLatestVersion() error = %v", err)
	}
	
	if version != "3.15.3" {
		t.Errorf("GetLatestVersion() = %v, want %v", version, "3.15.3")
	}
}

func TestPythonProvider_GetDownloadURL(t *testing.T) {
	provider := NewPythonProvider()
	
	tests := []struct {
		name    string
		version string
		arch    string
		want    string
		wantErr bool
	}{
		{
			name:    "Python 3.15.3 amd64 architecture",
			version: "3.15.3",
			arch:    "amd64",
			want:    "https://www.python.org/ftp/python/3.15.3/python-3.15.3-amd64.exe",
			wantErr: false,
		},
		{
			name:    "Python 3.14.11 amd64 architecture",
			version: "3.14.11",
			arch:    "amd64",
			want:    "https://www.python.org/ftp/python/3.14.11/python-3.14.11-amd64.exe",
			wantErr: false,
		},
		{
			name:    "Python 3.13.18 default architecture",
			version: "3.13.18",
			arch:    "",
			want:    "https://www.python.org/ftp/python/3.13.18/python-3.13.18-amd64.exe",
			wantErr: false,
		},
		{
			name:    "Python 3.12.16 amd64 architecture",
			version: "3.12.16",
			arch:    "amd64",
			want:    "https://www.python.org/ftp/python/3.12.16/python-3.12.16-amd64.exe",
			wantErr: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := provider.GetDownloadURL(tt.version, tt.arch)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetDownloadURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && got != tt.want {
				t.Errorf("GetDownloadURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPythonProvider_GetDefaultInstallPath(t *testing.T) {
	provider := NewPythonProvider()
	version := "3.15.3"
	
	path := provider.GetDefaultInstallPath(version)
	if path == "" {
		t.Error("GetDefaultInstallPath() returned empty path")
	}
	
	if !strings.Contains(path, "python") {
		t.Errorf("GetDefaultInstallPath() = %v, should contain 'python'", path)
	}
	
	if !strings.Contains(path, version) {
		t.Errorf("GetDefaultInstallPath() = %v, should contain version %v", path, version)
	}
}

func TestPythonProvider_Validate(t *testing.T) {
	provider := NewPythonProvider()
	
	tests := []struct {
		name    string
		version string
		wantErr bool
	}{
		{
			name:    "valid version",
			version: "3.15.3",
			wantErr: false,
		},
		{
			name:    "empty version",
			version: "",
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := provider.Validate(tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
