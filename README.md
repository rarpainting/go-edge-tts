# Edge TTS Go

Go implementation of Microsoft Edge's online text-to-speech service.

## Installation

```bash
git clone https://github.com/go-edge-tts/edge-tts-go
cd edge-tts-go
go build -o edge-tts ./cmd/edge-tts
go build -o edge-playback ./cmd/edge-playback
```

## Usage

### List available voices

```bash
./edge-tts list-voices
```

### Generate speech from text

```bash
# Basic usage
./edge-tts tts --text "Hello, world!" --write-media hello.mp3

# With custom voice and settings
./edge-tts tts \
  --text "Hello, world!" \
  --voice "en-US-EmmaMultilingualNeural" \
  --rate "+50%" \
  --volume "+10%" \
  --pitch "+50Hz" \
  --write-media hello.mp3 \
  --write-subtitles hello.srt
```

### Play immediately with mpv

```bash
./edge-playback --text "Hello, world!" --voice "en-US-EmmaMultilingualNeural"
```

## API Usage

```go
package main

import (
    "fmt"
    "log"
    "time"

    "go-edge-tts/pkg/tts"
)

func main() {
    // Create communicator
    comm, err := tts.NewCommunicate("Hello, world!", "en-US-EmmaMultilingualNeural")
    if err != nil {
        log.Fatal(err)
    }

    // Stream audio and metadata
    chunkChan, errChan := comm.Stream()
    
    for {
        select {
        case chunk, ok := <-chunkChan:
            if !ok {
                return
            }
            fmt.Printf("Chunk type: %s\n", chunk.Type)
            if chunk.Type == "audio" {
                fmt.Printf("Audio data: %d bytes\n", len(chunk.Data))
            }
        case err := <-errChan:
            log.Fatal(err)
        }
    }

    // Or save directly to file
    if err := comm.Save("output.mp3", "metadata.json"); err != nil {
        log.Fatal(err)
    }
}
```

## Configuration

### Voice Options

- `voice`: Voice name (default: `en-US-EmmaMultilingualNeural`)
- `rate`: Speech rate (e.g., `+50%`, `-50%`, default: `+0%`)
- `volume`: Speech volume (e.g., `+50%`, `-50%`, default: `+0%`)
- `pitch`: Speech pitch (e.g., `+50Hz`, `-50Hz`, default: `+0Hz`)
- `boundary`: Boundary type for metadata (`WordBoundary` or `SentenceBoundary`)

### Proxy Support

Use `--proxy` or `WithProxy()` option to specify a proxy server:

```bash
./edge-tts tts --text "Hello" --proxy "http://proxy.example.com:8080" --write-media hello.mp3
```

## Dependencies

- Go 1.21+
- gorilla/websocket - WebSocket client
- urfave/cli/v2 - Command line interface

## License

This project is a Go port of the original [edge-tts](https://github.com/rany2/edge-tts) Python library.