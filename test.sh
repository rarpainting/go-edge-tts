#!/bin/bash

# Test script for edge-tts-go

set -e

echo "Testing edge-tts-go..."

# Build first
./build.sh

echo ""
echo "Test 1: List voices..."
./bin/edge-tts list-voices | head -20

echo ""
echo "Test 2: Generate TTS..."
./bin/edge-tts tts --text "Hello, world! This is a test of edge-tts-go." --write-media test_output.mp3

if [ -f test_output.mp3 ]; then
    echo "✓ Audio file created successfully"
    ls -la test_output.mp3
else
    echo "✗ Audio file not created"
    exit 1
fi

echo ""
echo "Test 3: Generate with subtitles..."
./bin/edge-tts tts \
  --text "Hello, world! This is a test with subtitles." \
  --write-media test_with_subs.mp3 \
  --write-subtitles test_with_subs.srt

if [ -f test_with_subs.srt ]; then
    echo "✓ Subtitle file created successfully"
    head -10 test_with_subs.srt
else
    echo "✗ Subtitle file not created"
    exit 1
fi

echo ""
echo "Test 4: Generate with custom settings..."
./bin/edge-tts tts \
  --text "This is a faster version of the test." \
  --voice "en-US-EmmaMultilingualNeural" \
  --rate "+50%" \
  --pitch "+10Hz" \
  --write-media test_custom.mp3

if [ -f test_custom.mp3 ]; then
    echo "✓ Custom settings test successful"
    ls -la test_custom.mp3
else
    echo "✗ Custom settings test failed"
    exit 1
fi

echo ""
echo "All tests passed! Cleaning up test files..."
rm -f test_output.mp3 test_with_subs.mp3 test_with_subs.srt test_custom.mp3

echo "✓ All tests completed successfully!"