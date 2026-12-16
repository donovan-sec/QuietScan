package storage

import (
	"testing"
	"time"

	"quietscan/types"
)

func TestSaveScanResultDoesNotDeadlock(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	done := make(chan struct{})
	go func() {
		SaveScanResult(&types.ScanResult{
			Timestamp: time.Now(),
			Devices:   []types.DeviceEntry{{IP: "192.168.1.9"}},
		})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("SaveScanResult deadlocked while loading history under the file lock")
	}

	history := LoadHistory()
	if len(history) != 1 || len(history[0].Devices) != 1 || history[0].Devices[0].IP != "192.168.1.9" {
		t.Fatalf("history = %+v", history)
	}
}
