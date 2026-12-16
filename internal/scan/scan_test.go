package scan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ostafen/digler/pkg/sysinfo"
)

func TestDeviceSizeFromDevices(t *testing.T) {
	devices := []sysinfo.DeviceInfo{
		{Path: "/dev/rdisk4", Size: 4096},
		{Path: "/dev/sdb", Size: 8192},
	}

	tests := []struct {
		path string
		want uint64
	}{
		{"/dev/rdisk4", 4096},
		{"/dev/disk4", 4096},
		{"/dev/sdb", 8192},
		{"/dev/missing", 0},
	}
	for _, tc := range tests {
		if got := deviceSizeFromDevices(devices, tc.path); got != tc.want {
			t.Errorf("deviceSizeFromDevices(%q) = %d, want %d", tc.path, got, tc.want)
		}
	}
}

func TestDiscoverPartitionsFallsBackToFullImageSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "disk.img")
	data := make([]byte, 1024)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	partitions, err := DiscoverPartitions(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(partitions) != 1 {
		t.Fatalf("partitions = %d, want 1", len(partitions))
	}
	if partitions[0].Size != uint64(len(data)) {
		t.Fatalf("partition size = %d, want %d", partitions[0].Size, len(data))
	}
}
