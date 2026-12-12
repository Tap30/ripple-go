package ripple

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	tests := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{
			name: "build info unavailable",
			want: developmentVersion,
		},
		{
			name: "dependency version",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "v2.0.0"}}},
			ok:   true,
			want: "2.0.0",
		},
		{
			name: "dependency incompatible version",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "v2.0.0+incompatible"}}},
			ok:   true,
			want: "2.0.0",
		},
		{
			name: "development dependency version",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "(devel)"}}},
			ok:   true,
			want: developmentVersion,
		},
		{
			name: "main module version",
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v1.2.0"}},
			ok:   true,
			want: "1.2.0",
		},
		{
			name: "no matching module",
			info: &debug.BuildInfo{Main: debug.Module{Path: "example.com/other"}},
			ok:   true,
			want: developmentVersion,
		},
	}

	original := readBuildInfo
	defer func() { readBuildInfo = original }()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readBuildInfo = func() (*debug.BuildInfo, bool) { return tt.info, tt.ok }
			if got := resolveVersion(); got != tt.want {
				t.Fatalf("resolveVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeVersion(t *testing.T) {
	tests := map[string]string{
		"":                    "",
		"(devel)":             "",
		"v1.2.3":              "1.2.3",
		"v1.2.3+incompatible": "1.2.3",
		"1.2.3+incompatible":  "1.2.3",
	}
	for input, want := range tests {
		if got := normalizeVersion(input); got != want {
			t.Fatalf("normalizeVersion(%q) = %q, want %q", input, got, want)
		}
	}
}
