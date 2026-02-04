package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/myuser/iso-writer/pkg/flasher"
	"github.com/myuser/iso-writer/pkg/usb"
	"github.com/myuser/iso-writer/pkg/utils"
)

func main() {
	a := app.New()
	w := a.NewWindow("AVA - USB Creator")
	w.Resize(fyne.NewSize(450, 600))

	// State
	var devices []usb.Device
	var selectedDevice *usb.Device
	var isoPath string

	// UI Elements

	// --- Header ---
	headerLabel := widget.NewLabelWithStyle("Drive Properties", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// Theme Toggle
	themeToggle := widget.NewRadioGroup([]string{"Dark", "Light"}, func(s string) {
		if s == "Dark" {
			a.Settings().SetTheme(theme.DarkTheme())
		} else {
			a.Settings().SetTheme(theme.LightTheme())
		}
	})
	themeToggle.Horizontal = true
	themeToggle.SetSelected("Dark") // Default

	headerContainer := container.NewBorder(nil, nil, headerLabel, themeToggle)

	// --- Device Selection ---
	deviceSelect := widget.NewSelect([]string{}, func(s string) {
		for i, d := range devices {
			label := fmt.Sprintf("%s (%s) - %s", d.Model, d.SizeHuman, d.Path)
			if label == s {
				selectedDevice = &devices[i]
				break
			}
		}
	})
	deviceSelect.PlaceHolder = "Select a device..."

	refreshBtn := widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), func() {
		// logic added below
	})

	deviceContainer := container.NewBorder(nil, nil, nil, refreshBtn, deviceSelect)

	// --- Boot Selection (ISO) ---
	isoLabel := widget.NewLabel("Disk or ISO image (Please select)")
	isoEntry := widget.NewEntry()
	isoEntry.Disable()
	isoEntry.PlaceHolder = "No ISO selected"

	isoBtn := widget.NewButton("SELECT", func() {
		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if reader == nil {
				return
			}
			isoPath = reader.URI().Path()
			isoEntry.SetText(isoPath)
			isoLabel.SetText("Boot selection: " + reader.URI().Name())
		}, w)
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".iso", ".img"}))
		fd.Show()
	})

	isoContainer := container.NewBorder(nil, nil, nil, isoBtn, isoEntry)

	// --- Partition / Target System (Visual only for now) ---
	schemeSelect := widget.NewSelect([]string{"MBR", "GPT"}, nil)
	schemeSelect.SetSelected("MBR")
	// schemeSelect.Disable() - Enabled for user selection

	targetSysSelect := widget.NewSelect([]string{"BIOS or UEFI"}, nil)
	targetSysSelect.SetSelected("BIOS or UEFI")
	// targetSysSelect.Disable() - Enabled for user selection

	// --- Format Options ---
	formatLabel := widget.NewLabel("Format Options")
	formatLabel.TextStyle = fyne.TextStyle{Bold: true}

	fsSelect := widget.NewSelect([]string{"FAT32", "NTFS", "EXT4"}, nil)
	fsSelect.SetSelected("FAT32")
	// fsSelect.Disable() - Enabled for user selection

	// --- Status & Progress ---
	progressBar := widget.NewProgressBar()
	statusLabel := widget.NewLabel("Ready")

	logEntry := widget.NewMultiLineEntry()
	logEntry.Disable()
	logEntry.TextStyle = fyne.TextStyle{Monospace: true}

	appendLog := func(msg string) {
		timestamp := time.Now().Format("15:04:05")
		logEntry.SetText(logEntry.Text + fmt.Sprintf("[%s] %s\n", timestamp, msg))
		logEntry.CursorRow = len(logEntry.Text) // Scroll to bottom mechanism? Fyne auto-scrolls somewhat or user scrolls
	}

	// --- Helper Functions ---
	refreshDevices := func() {
		var err error
		devices, err = usb.ListDevices()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		options := []string{}
		for _, d := range devices {
			label := fmt.Sprintf("%s (%s) - %s", d.Model, d.SizeHuman, d.Path)
			options = append(options, label)
		}
		deviceSelect.Options = options
		deviceSelect.Refresh()

		if len(devices) > 0 {
			deviceSelect.SetSelected(options[0])
		} else {
			deviceSelect.ClearSelected()
		}
		appendLog(fmt.Sprintf("Found %d devices", len(devices)))
	}

	// Connect refresh button
	refreshBtn.OnTapped = refreshDevices

	// --- Start Action ---
	startBtn := widget.NewButton("START", nil) // Callback set below
	startBtn.Importance = widget.HighImportance

	startBtn.OnTapped = func() {
		if selectedDevice == nil {
			dialog.ShowInformation("Error", "Please select a target device", w)
			return
		}
		if isoPath == "" {
			dialog.ShowInformation("Error", "Please select an ISO file", w)
			return
		}

		// Security Check: Root
		if !utils.IsRoot() {
			dialog.ShowInformation("Permission Denied", "Root privileges are required to flash devices.\nPlease run this application with sudo or pkexec.", w)
			return
		}

		// Confirmation Dialog
		confirmMsg := fmt.Sprintf("WARNING: ALL DATA ON DEVICE %s WILL BE DESTROYED.\n\nTo continue, click OK.", selectedDevice.Path)
		dialog.ShowConfirm("WARNING", confirmMsg, func(b bool) {
			if !b {
				return
			}

			// START FLASHING
			startBtn.Disable()
			deviceSelect.Disable()
			isoBtn.Disable()
			progressBar.SetValue(0)
			statusLabel.SetText("Unmounting...")
			appendLog("Unmounting device...")

			go func() {
				// 1. Unmount
				if err := usb.UnmountDevice(*selectedDevice); err != nil {
					appendLog("Error unmounting: " + err.Error())
					statusLabel.SetText("Error")
					startBtn.Enable()
					deviceSelect.Enable()
					isoBtn.Enable()
					return
				}

				// 2. Flash
				statusLabel.SetText("Writing...")
				appendLog(fmt.Sprintf("Writing %s to %s", isoPath, selectedDevice.Path))

				err := flasher.FlashISO(isoPath, selectedDevice.Path, func(progress float64, speed string) {
					progressBar.SetValue(progress)
					statusLabel.SetText(fmt.Sprintf("Writing... %.1f%% (%s)", progress*100, speed))
				})

				// 3. Complete
				startBtn.Enable()
				deviceSelect.Enable()
				isoBtn.Enable()

				if err != nil {
					statusLabel.SetText("Failed")
					appendLog("Error: " + err.Error())
					dialog.ShowError(err, w)
				} else {
					statusLabel.SetText("READY")
					progressBar.SetValue(1.0)
					appendLog("Operation completed successfully.")
					dialog.ShowInformation("Success", "Device is ready!", w)
				}
			}()
		}, w)
	}

	// --- Layout Construction ---
	// Using generic containers to mimic the layout

	// Drive Properties Section
	driveProps := container.NewVBox(
		headerContainer, // Updated header with toggle
		deviceContainer,
		widget.NewLabel("Boot selection"),
		isoContainer,
		widget.NewLabel("Partition scheme"),
		schemeSelect,
		widget.NewLabel("Target system"),
		targetSysSelect,
	)

	driveCard := widget.NewCard("Drive Properties", "", driveProps)

	// Format Options Section
	formatProps := container.NewVBox(
		widget.NewLabel("File system"),
		fsSelect,
	)
	formatCard := widget.NewCard("Format Options", "", formatProps)

	// Status Section
	statusSection := container.NewVBox(
		widget.NewSeparator(),
		statusLabel,
		progressBar,
		container.NewGridWithColumns(2,
			layout.NewSpacer(), // spacer left of start button? No, usually start is right.
			startBtn,
		),
	)

	// Log Section (Expander-like)
	logContainer := container.NewVBox(
		widget.NewLabel("Log"),
		container.NewGridWrap(fyne.NewSize(400, 150), logEntry),
	)

	// Main Content
	content := container.NewVBox(
		driveCard,
		formatCard,
		statusSection,
		logContainer,
	)

	// Add a scroll container just in case height > window
	scroll := container.NewVScroll(content)

	w.SetContent(scroll)

	// Initial Refresh
	refreshDevices()

	w.ShowAndRun()
}
