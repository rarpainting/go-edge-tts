#!/bin/bash

# Demo script for edge-tts-go

echo "=== Edge TTS Go Demo ==="
echo

# Build the binaries
echo "Building binaries..."
./build.sh
echo

# Demo 1: List voices
echo "Demo 1: Listing available voices"
echo "-----------------------------"
./bin/edge-tts list-voices | head -10
echo

# Demo 2: Basic TTS generation
echo "Demo 2: Basic TTS generation"
echo "------------------------------"
echo "Generating audio: 'Hello from Go edge-tts!'"
./bin/edge-tts tts --text "Hello from Go edge-tts!" --write-media demo_hello.mp3
if [ -f demo_hello.mp3 ]; then
    echo "✓ Successfully generated demo_hello.mp3 ($(ls -lh demo_hello.mp3 | awk '{print $5}'))"
fi
echo

# Demo 3: TTS with subtitles
echo "Demo 3: TTS with subtitles"
echo "---------------------------"
echo "Generating audio with subtitles: 'Welcome to the Go version of edge-tts!'"
./bin/edge-tts tts --text "Welcome to the Go version of edge-tts!" --write-media demo_welcome.mp3 --write-subtitles demo_welcome.srt
if [ -f demo_welcome.mp3 ]; then
    echo "✓ Successfully generated demo_welcome.mp3 ($(ls -lh demo_welcome.mp3 | awk '{print $5}'))"
fi
if [ -f demo_welcome.srt ]; then
    echo "✓ Successfully generated demo_welcome.srt ($(ls -lh demo_welcome.srt | awk '{print $5}'))"
    echo "  First few subtitle entries:"
    head -3 demo_welcome.srt | sed 's/^/    /'
fi
echo

# Demo 4: Custom voice settings
echo "Demo 4: Custom voice settings"
echo "-----------------------------"
echo "Generating audio with custom settings (faster rate, higher pitch)..."
./bin/edge-tts tts \
  --text "This is synthesized with a faster rate and higher pitch." \
  --voice "en-US-EmmaMultilingualNeural" \
  --rate "+50%" \
  --pitch "+20Hz" \
  --write-media demo_custom.mp3
if [ -f demo_custom.mp3 ]; then
    echo "✓ Successfully generated demo_custom.mp3 ($(ls -lh demo_custom.mp3 | awk '{print $5}'))"
fi
echo

# Demo 5: Streaming without files
echo "Demo 5: Streaming metadata (no file output)"
echo "------------------------------------------"
echo "Streaming: 'This demonstrates real-time metadata generation.'"
timeout 5s ./bin/edge-tts tts --text "This demonstrates real-time metadata generation." || echo "✓ Stream completed (timeout after 5 seconds)"
echo

echo "=== Demo completed! ==="
echo "Generated files:"
ls -lh demo_* 2>/dev/null || echo "No files were generated"
echo
echo "You can play the audio files with any MP3 player:"
echo "  mpv demo_hello.mp3"
echo "  mpv demo_welcome.mp3"
echo
echo "Clean up demo files with: rm -f demo_*"