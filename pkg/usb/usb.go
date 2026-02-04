package usb

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type BlockDevice struct {
	Name       string        `json:"name"`
	Path       string        `json:"path"`
	Size       interface{}   `json:"size"` // lsblk -J can return string or number depending on version/flags. Using -b usually returns number.
	Model      string        `json:"model"`
	Type       string        `json:"type"`
	Tran       string        `json:"tran"`
	Rm         bool          `json:"rm"`
	Mountpoint string        `json:"mountpoint"`
	Children   []BlockDevice `json:"children,omitempty"`
}

type LsblkOutput struct {
	BlockDevices []BlockDevice `json:"blockdevices"`
}

// Device represents a simplified connection to a USB drive
type Device struct {
	Path        string
	Model       string
	SizeHuman   string
	SizeBytes   int64
	MountPoints []string
}

// ListDevices returns a list of removable USB devices.
func ListDevices() ([]Device, error) {
	// -J: JSON output
	// -b: Size in bytes
	// -o: Columns
	// -p: Full path (preferred over constructing /dev/...)
	cmd := exec.Command("lsblk", "-J", "-b", "-o", "NAME,SIZE,MODEL,TYPE,TRAN,RM,MOUNTPOINT,PATH")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run lsblk: %w", err)
	}

	var data LsblkOutput
	if err := json.Unmarshal(output, &data); err != nil {
		return nil, fmt.Errorf("failed to parse lsblk output: %w", err)
	}

	var devices []Device

	for _, bd := range data.BlockDevices {
		// Filter criteria:
		// 1. Must be a disk (type == "disk")
		// 2. Transports == "usb" OR Removable == true (Rm is generic for removable)
		// 3. Ignore if system disk (check valid path, reasonable heuristics)

		// Note: Rm is boolean in JSON if using proper version, sometimes "1"/"0".
		// But in Go struct `Rm bool`, json unmarshal handles true/false.
		// lsblk -J usually produces true/false literals.

		isUSB := strings.ToLower(bd.Tran) == "usb"
		isRemovable := bd.Rm

		if bd.Type == "disk" && (isUSB || isRemovable) {
			// Calculate size in struct
			// collect mountpoints from children
			mounts := []string{}
			if bd.Mountpoint != "" {
				mounts = append(mounts, bd.Mountpoint)
			}
			for _, child := range bd.Children {
				if child.Mountpoint != "" {
					mounts = append(mounts, child.Mountpoint)
				}
			}

			// Safety: Skip if any mountpoint is "/" or "/boot" just to be super safe
			isSystem := false
			for _, m := range mounts {
				if m == "/" || m == "/boot" || m == "/home" {
					isSystem = true
					break
				}
			}
			if isSystem {
				continue
			}

			sizeBytes := parseSize(bd.Size)

			d := Device{
				Path:        bd.Path,
				Model:       strings.TrimSpace(bd.Model),
				SizeBytes:   sizeBytes,
				SizeHuman:   formatBytes(sizeBytes),
				MountPoints: mounts,
			}
			if d.Path == "" {
				d.Path = "/dev/" + bd.Name
			}

			devices = append(devices, d)
		}
	}

	return devices, nil
}

func parseSize(v interface{}) int64 {
	switch val := v.(type) {
	case float64:
		return int64(val)
	case string:
		// parse string if needed, lsblk -b usually fits in number but JSON spec is tricky
		// leaving simple for now
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return int64(f)
	}
	return 0
}

func formatBytes(b int64) string {
	const unit = 1000
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "kMGTPE"[exp])
}

// UnmountDevice parses current mount points for the device and unmounts them.
func UnmountDevice(d Device) error {
	// Re-verify mounts just in case
	// For simplicity, we just iterate the known MountPoints from the listing
	// But it is safer to check /proc/mounts or run lsblk again.
	// We'll trust the struct for this starter project or just define that the caller ensures freshness.

	// A better approach: Run umount on the device path partitions?
	// Usually `umount /dev/sdb1` etc.
	// Since we know the children, we should probably listing fresh or trying to unmount partitions.
	// Helper: just run umount on the known mountpoints.

	for _, mp := range d.MountPoints {
		if mp == "" {
			continue
		}
		// Lazy unmount if needed? No, standard umount.
		cmd := exec.Command("umount", mp)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to unmount %s: %s (err: %w)", mp, string(output), err)
		}
	}
	return nil
}
