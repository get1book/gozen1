package task

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCalculateConcurrency(t *testing.T) {
	tests := []struct {
		name        string
		configured  int
		totalSize   int64
		wantMin    int
		wantMax    int
	}{
		{"configured override", 4, 0, 4, 4},
		{"very small file", 0, 1024*1024, 1, 4},
		{"small file 32MB", 0, 32*1024*1024, 1, 4},
		{"small file 63MB", 0, 63*1024*1024, 1, 4},
		{"medium file 64MB", 0, 64*1024*1024, 1, 8},
		{"medium file 256MB", 0, 256*1024*1024, 1, 8},
		{"medium file 511MB", 0, 511*1024*1024, 1, 8},
		{"large file 512MB", 0, 512*1024*1024, 1, 16},
		{"large file 2GB", 0, 2*1024*1024*1024, 1, 16},
		{"large file 4GB", 0, 4*1024*1024*1024, 1, 32},
		{"very large file 5GB", 0, 5*1024*1024*1024, 1, 32},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateConcurrency(tt.configured, tt.totalSize)
			if tt.configured > 0 {
				if got != tt.configured {
					t.Errorf("CalculateConcurrency(%d, %d) = %d, want %d", tt.configured, tt.totalSize, got, tt.configured)
				}
				return
			}
			if got < tt.wantMin || got > tt.wantMax {
				t.Errorf("CalculateConcurrency(0, %d) = %d, want %d-%d", tt.totalSize, got, tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestResolveFilename(t *testing.T) {
	tests := []struct {
		name          string
		urlStr        string
		userOutput    string
		outputDir     string
		userSpecified bool
		wantContains string
	}{
		{"extract from URL", "http://example.com/file.zip", "", ".", false, "file.zip"},
		{"user output", "http://example.com/file.zip", "custom.zip", ".", true, "custom.zip"},
		{"with output dir", "http://example.com/file.zip", "", "/tmp", false, "file.zip"},
		{"empty URL path", "http://example.com/", "", ".", false, "downloaded_file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveFilename(tt.urlStr, tt.userOutput, tt.outputDir, tt.userSpecified)
			if tt.wantContains != "" && got != tt.wantContains {
				if !filepath.IsAbs(got) && got != tt.wantContains {
					t.Errorf("ResolveFilename() = %s, want %s", got, tt.wantContains)
				}
			}
		})
	}
}

func TestLoadURLs(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "urls.txt")
	urlsContent := `
http://example.com/file1.zip
# this is a comment
http://example.com/file2.zip

http://example.com/file3.zip
`
	if err := os.WriteFile(tmpFile, []byte(urlsContent), 0644); err != nil {
		t.Fatalf("create temp file failed: %v", err)
	}

	urls, err := LoadURLs(nil, tmpFile)
	if err != nil {
		t.Fatalf("LoadURLs() error = %v", err)
	}

	if len(urls) != 3 {
		t.Errorf("LoadURLs() returned %d URLs, want 3", len(urls))
	}
}

func TestLoadURLs_Mixed(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "mixed.txt")
	if err := os.WriteFile(tmpFile, []byte("http://fromfile.com/a.zip"), 0644); err != nil {
		t.Fatalf("create temp file failed: %v", err)
	}

	got, err := LoadURLs([]string{"http://cmdline.com/b.zip"}, tmpFile)
	if err != nil {
		t.Fatalf("LoadURLs() error = %v", err)
	}

	if len(got) != 2 {
		t.Errorf("LoadURLs() returned %d URLs, want 2", len(got))
	}
	if got[0] != "http://cmdline.com/b.zip" {
		t.Errorf("LoadURLs() first URL = %s, want http://cmdline.com/b.zip", got[0])
	}
}

func TestStatus(t *testing.T) {
	if StatusSuccess != 0 {
		t.Errorf("StatusSuccess = %d, want 0", StatusSuccess)
	}
	if StatusFailed != 1 {
		t.Errorf("StatusFailed = %d, want 1", StatusFailed)
	}
	if StatusCanceled != 2 {
		t.Errorf("StatusCanceled = %d, want 2", StatusCanceled)
	}
}