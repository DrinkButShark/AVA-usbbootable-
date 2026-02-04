package flasher

import (
	"fmt"
	"io"
	"os"
	"time"
)

// ProgressWriter wraps an io.Writer and updates value via channel
type ProgressWriter struct {
	Total      int64
	Written    int64
	Descriptor io.Writer
	OnProgress func(float64, string) // Percentage 0-1.0, Speed string
	startTime  time.Time
}

func (pw *ProgressWriter) Write(p []byte) (int, error) {
	n, err := pw.Descriptor.Write(p)
	pw.Written += int64(n)
	if pw.OnProgress != nil {
		ratio := float64(pw.Written) / float64(pw.Total)

		// Simple speed calc
		duration := time.Since(pw.startTime).Seconds()
		speed := ""
		if duration > 1 {
			bps := float64(pw.Written) / duration
			speed = fmt.Sprintf("%.1f MB/s", bps/1024/1024)
		}

		pw.OnProgress(ratio, speed)
	}
	return n, err
}

// FlashISO writes the ISO content to the target device.
// It assumes the device is unmounted.
func FlashISO(isoPath string, devicePath string, onProgress func(float64, string)) error {
	// Open ISO
	isoFile, err := os.Open(isoPath)
	if err != nil {
		return fmt.Errorf("failed to open ISO: %w", err)
	}
	defer isoFile.Close()

	isoStat, err := isoFile.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat ISO: %w", err)
	}
	isoSize := isoStat.Size()

	// Open Target Device
	// O_WRONLY: Write only
	// O_SYNC: Synchronous I/O (slower but safer for USB flashing to ensure data integrity during write)
	// Actually, O_SYNC might be too slow. Better to use O_WRONLY and call Sync() at the end explicitly.
	// But let's use O_WRONLY | O_TRUNC is not needed for block devices usually, just O_WRONLY.
	destFile, err := os.OpenFile(devicePath, os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open target device %s: %w", devicePath, err)
	}
	defer destFile.Close()

	// Prepare ProgressWriter
	pw := &ProgressWriter{
		Total:      isoSize,
		Descriptor: destFile,
		OnProgress: onProgress,
		startTime:  time.Now(),
	}

	// Buffer: 4MB is usually optimal for USB 2.0/3.0
	buf := make([]byte, 4*1024*1024)

	// Copy
	if _, err := io.CopyBuffer(pw, isoFile, buf); err != nil {
		return fmt.Errorf("write failed: %w", err)
	}

	// Force Sync
	// Notify "Syncing..."
	if onProgress != nil {
		onProgress(1.0, "Syncing buffers...")
	}
	if err := destFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync device: %w", err)
	}

	return nil
}
