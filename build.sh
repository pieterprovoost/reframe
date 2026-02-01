#!/bin/bash

# Build script for Reframe macOS app

APP_NAME="Reframe.app"
BUNDLE_DIR="${APP_NAME}/Contents"
MACOS_DIR="${BUNDLE_DIR}/MacOS"
RESOURCES_DIR="${BUNDLE_DIR}/Resources"

echo "Building Reframe macOS app..."

# Build the Go binary
echo "Compiling Go application..."
go build -o reframe main.go

if [ $? -ne 0 ]; then
    echo "Error: Go build failed"
    exit 1
fi

# Create app bundle structure
echo "Creating app bundle structure..."
rm -rf "${APP_NAME}"
mkdir -p "${MACOS_DIR}"
mkdir -p "${RESOURCES_DIR}"

# Copy binary to app bundle
cp reframe "${MACOS_DIR}/reframe"
chmod +x "${MACOS_DIR}/reframe"

# Copy Info.plist
cp Info.plist "${BUNDLE_DIR}/Info.plist"

# Copy icon if it exists
if [ -f "AppIcon.icns" ]; then
	echo "Copying app icon..."
	cp AppIcon.icns "${RESOURCES_DIR}/AppIcon.icns"
fi

echo "App bundle created: ${APP_NAME}"
echo ""
echo "To install:"
echo "  cp -r ${APP_NAME} /Applications/"
echo ""
echo "To use:"
echo "  1. Select multiple text files in Finder"
echo "  2. Right-click and choose 'Open With' > 'Reframe'"
echo "  3. The app will generate load_dataframes.R in the same folder"

