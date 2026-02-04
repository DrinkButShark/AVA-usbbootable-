#!/bin/bash
set -e

# Create build directory
mkdir -p build

echo "Building USB Creator..."
go build -o build/iso-writer ./cmd/iso-writer

echo "Build successful."
echo "Requesting root privileges to access USB devices..."

# Try pkexec, fall back to sudo if needed or let user know
if command -v pkexec >/dev/null; then
    pkexec env DISPLAY=$DISPLAY XAUTHORITY=$XAUTHORITY ./build/iso-writer
else
    echo "pkexec not found, trying sudo..."
    sudo ./build/iso-writer
fi
