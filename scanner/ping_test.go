package scanner

import (
	"reflect"
	"testing"
)

func TestPingArgs(t *testing.T) {
	cases := []struct {
		name      string
		goos      string
		timeoutMs int
		want      []string
	}{
		{
			name:      "windows milliseconds",
			goos:      "windows",
			timeoutMs: 2000,
			want:      []string{"ping", "-n", "1", "-w", "2000", "192.168.1.1"},
		},
		{
			name:      "darwin milliseconds",
			goos:      "darwin",
			timeoutMs: 2000,
			want:      []string{"ping", "-c", "1", "-W", "2000", "192.168.1.1"},
		},
		{
			name:      "linux seconds",
			goos:      "linux",
			timeoutMs: 2000,
			want:      []string{"ping", "-c", "1", "-W", "2", "192.168.1.1"},
		},
		{
			name:      "linux rounds up partial seconds",
			goos:      "linux",
			timeoutMs: 1500,
			want:      []string{"ping", "-c", "1", "-W", "2", "192.168.1.1"},
		},
		{
			name:      "linux clamps to five seconds",
			goos:      "linux",
			timeoutMs: 30000,
			want:      []string{"ping", "-c", "1", "-W", "5", "192.168.1.1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := pingArgs(tc.goos, tc.timeoutMs, "192.168.1.1")
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("pingArgs(%s, %d) = %#v, want %#v", tc.goos, tc.timeoutMs, got, tc.want)
			}
		})
	}
}
