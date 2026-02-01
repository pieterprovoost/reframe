#!/bin/bash

# Script to create AppIcon.icns from an image file
# Usage: ./create_icon.sh <input_image>
# Input can be PNG, JPG, or any format supported by sips

if [ $# -eq 0 ]; then
    echo "Usage: $0 <input_image>"
    echo "Example: $0 icon.png"
    exit 1
fi

INPUT_IMAGE="$1"

if [ ! -f "$INPUT_IMAGE" ]; then
    echo "Error: Input image not found: $INPUT_IMAGE"
    exit 1
fi

ICONSET_DIR="AppIcon.iconset"
OUTPUT="AppIcon.icns"

echo "Creating icon set from $INPUT_IMAGE..."

# Create iconset directory
rm -rf "$ICONSET_DIR"
mkdir -p "$ICONSET_DIR"

# Generate all required icon sizes
sips -z 16 16     "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_16x16.png" > /dev/null
sips -z 32 32     "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_16x16@2x.png" > /dev/null
sips -z 32 32     "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_32x32.png" > /dev/null
sips -z 64 64     "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_32x32@2x.png" > /dev/null
sips -z 128 128   "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_128x128.png" > /dev/null
sips -z 256 256   "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_128x128@2x.png" > /dev/null
sips -z 256 256   "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_256x256.png" > /dev/null
sips -z 512 512   "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_256x256@2x.png" > /dev/null
sips -z 512 512   "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_512x512.png" > /dev/null
sips -z 1024 1024 "$INPUT_IMAGE" --out "$ICONSET_DIR/icon_512x512@2x.png" > /dev/null

# Create .icns file
iconutil -c icns "$ICONSET_DIR" -o "$OUTPUT"

# Clean up iconset directory
rm -rf "$ICONSET_DIR"

if [ -f "$OUTPUT" ]; then
    echo "Success! Created $OUTPUT"
    echo "Now run ./build.sh to rebuild the app with the icon"
else
    echo "Error: Failed to create $OUTPUT"
    exit 1
fi

