#!/bin/bash

# Build script for edge-tts-go

set -e

echo "Building edge-tts-go..."

# Create build directory
mkdir -p bin

# Build edge-tts
echo "Building edge-tts..."
go build -o bin/edge-tts ./cmd/edge-tts

# Build edge-playback
echo "Building edge-playback..."
go build -o bin/edge-playback ./cmd/edge-playback

# Make binaries executable
chmod +x bin/edge-tts bin/edge-playback

echo "Build complete! Binaries available in ./bin/"
echo ""
echo "Usage:"
echo "  ./bin/edge-tts list-voices"
echo "  ./bin/edge-tts tts --text 'Hello, world!' --write-media hello.mp3"
echo "  ./bin/edge-playback --text 'Hello, world!'"