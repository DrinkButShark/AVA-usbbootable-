# AVA - Linux USB Creator

**AVA** is a modern, lightweight, and reliable USB bootable creator tool for Linux, written in Go and Fyne. Designed to be a Linux alternative to Rufus, AVA provides a simple graphical interface to flash ISO images to USB drives safely and efficiently.

<p align="center">
  <img src="Icon.png" alt="AVA Icon" width="128"/>
</p>

## Features

- **🚀 Simple & Fast**: Streamlined UI for quick flashing.
- **🛡️ Safe**: Automatically checks for system drives to prevent accidental data loss.
- **🌗 Theme Support**: Native **Dark** and **Light** mode support.
- **📦 Portable**: Distributed as an AppImage - runs on almost any Linux distro without installation.
- **🐧 Native**: Built with Go and pure usage of Linux system tools (`lsblk`, `dd` logic).

## Download

Grab the latest release from the [Releases](https://github.com/yourusername/ava/releases) page.

**Recommended**: Download the `.AppImage` file for instant usage.

```bash
chmod +x AVA-x86_64.AppImage
./AVA-x86_64.AppImage
```

## Usage Guide

1.  **Launch AVA**: Run the AppImage or binary.
    *   *Note*: Flashing a USB drive requires root privileges. If you run AVA as a normal user, you will be prompted to authenticate (via `pkexec` or `sudo`) when clicking Start, or you should run the app with `sudo` directly if needed (`sudo ./AVA-x86_64.AppImage`).
2.  **Select Device**: Plug in your USB drive. AVA detects removable drives automatically. Select your target drive from the dropdown.
    *   *Tip*: Click the "Refresh" icon if your drive doesn't appear immediately.
3.  **Select ISO**: Click **SELECT** to choose your bootable ISO image (e.g., Ubuntu, Fedora, Windows).
4.  **Settings**:
    *   **Partition Scheme**: MBR or GPT (Visual indicator, flashing is done via raw copy).
    *   **Filesystem**: Format type indicator.
5.  **Start**: Click **START**.
    *   ⚠️ **Warning**: All data on the selected USB drive will be erased!
    *   Confirm the warning dialog.
6.  **Wait**: Watch the progress bar. AVA will unmount the device, write the data, and sync buffers to ensure safety.

## Building from Source

### Prerequisites
-   **Go**: 1.21 or higher
-   **C Compiler**: `gcc`
-   **Fyne Dependencies**:
    *   **Debian/Ubuntu**: `sudo apt-get install gcc libgl1-mesa-dev xorg-dev`
    *   **Fedora**: `sudo dnf install gcc libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel mesa-libGL-devel libXi-devel`
    *   **Arch**: `sudo pacman -S go gcc libgl xorg-server-devel`

### Build Steps

1.  Clone the repository:
    ```bash
    git clone https://github.com/yourusername/ava.git
    cd ava
    ```

2.  Run the runner script (handles build + run):
    ```bash
    ./run.sh
    ```

3.  Or build manually:
    ```bash
    go build -o ava ./cmd/iso-writer
    sudo ./ava
    ```

### Building AppImage

To generate a standalone AppImage:

```bash
./build-appimage.sh
```
This will create `AVA-x86_64.AppImage` in the current directory.

## Contributing

Pull requests are welcome! For major changes, please open an issue first to discuss what you would like to change.

## License

[MIT](https://choosealicense.com/licenses/mit/)
