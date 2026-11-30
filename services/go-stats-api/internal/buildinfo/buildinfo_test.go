package buildinfo

import (
	"runtime/debug"
	"testing"
)

func TestFromSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings []debug.BuildSetting
		want     string
	}{
		{name: "sem Git", want: "dev"},
		{name: "commit", settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef0123"}}, want: "0123456789ab"},
		{
			name: "com alterações",
			settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: "abc123"},
				{Key: "vcs.modified", Value: "true"},
			},
			want: "abc123-dirty",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fromSettings(tt.settings); got != tt.want {
				t.Errorf("fromSettings = %q, esperava %q", got, tt.want)
			}
		})
	}
}

func TestStringPrefersLdflags(t *testing.T) {
	old := Version
	t.Cleanup(func() { Version = old })
	Version = "v1.2.3"
	if String() != "v1.2.3" {
		t.Errorf("String() = %q", String())
	}
}
