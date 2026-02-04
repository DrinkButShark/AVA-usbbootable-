#!/bin/bash
set -e

# Configuration
APP_NAME="AVA"
APP_DIR="build/AppDir"
ICON_NAME="usb-writer"

echo "=== Building AppImage for $APP_NAME ==="

# 1. Build the binary
echo "Building Go binary..."
mkdir -p build
go build -o build/$APP_NAME ./cmd/iso-writer

# 2. Check for appimagetool
if ! command -v appimagetool &> /dev/null; then
    if [ ! -f "appimagetool-x86_64.AppImage" ]; then
        echo "appimagetool not found. Downloading..."
        wget https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage
        chmod +x appimagetool-x86_64.AppImage
    fi
    APPIMAGETOOL="./appimagetool-x86_64.AppImage"
else
    APPIMAGETOOL="appimagetool"
fi

# 3. Create AppDir Structure
echo "Creating AppDir structure..."
rm -rf $APP_DIR
mkdir -p $APP_DIR/usr/bin
mkdir -p $APP_DIR/usr/share/applications
mkdir -p $APP_DIR/usr/share/icons/hicolor/256x256/apps

# 4. Copy Files
cp build/$APP_NAME $APP_DIR/usr/bin/
cp Icon.png $APP_DIR/usr/share/icons/hicolor/256x256/apps/$ICON_NAME.png
cp Icon.png $APP_DIR/$ICON_NAME.png # Icon in root for AppRun

# 5. Create Desktop Entry
DESKTOP_FILE="$APP_DIR/usr/share/applications/$APP_NAME.desktop"
cat > "$DESKTOP_FILE" <<EOF
[Desktop Entry]
Type=Application
Name=AVA
Comment=Create bootable USB drives
Exec=$APP_NAME
Icon=$ICON_NAME
Categories=Utility;System;
Terminal=false
EOF

# Link desktop file to root of AppDir
# Use relative path for symlink if possible, or simple filename if in same dir, strictly:
# ln -s usr/share/applications/usb-writer.desktop build/AppDir/usb-writer.desktop
ln -sf usr/share/applications/$APP_NAME.desktop $APP_DIR/$APP_NAME.desktop

# 6. Create AppRun content
# Since we might need root, we should handle that.
# However, AppImages usually run as user. Elevating inside is trickier.
# Fyne apps use standard libraries.
# We will use valid AppRun shim or just symlink to binary if no special env needed.
# But usually AppRun sets up LD_LIBRARY_PATH.
# Since Fyne 2.0+ is mostly static-ish (cgo), it depends on system glibc/x11 which are expected on host.
# We can just symlink usr/bin/app to AppRun for simplicity, 
# or use a simple script.

cat > $APP_DIR/AppRun <<EOF
#!/bin/bash
HERE="\$(dirname "\$(readlink -f "\${0}")")"
export PATH="\${HERE}/usr/bin:\${PATH}"
exec "${APP_NAME}" "\$@"
EOF
chmod +x $APP_DIR/AppRun

# 7. Generate AppImage
echo "Generating AppImage..."
# ARCH needs to be set for appimagetool sometimes
export ARCH=x86_64
$APPIMAGETOOL $APP_DIR --runtime-file ./runtime-x86_64

echo "Success! Build complete."
ls -lh *.AppImage
