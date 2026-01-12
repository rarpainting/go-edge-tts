package tts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"go-edge-tts/pkg/consts"
	"go-edge-tts/pkg/drm"
	"go-edge-tts/pkg/types"
	"go-edge-tts/pkg/utils"
)

// Communicate handles TTS communication
type Communicate struct {
	config         types.TTSConfig
	texts          [][]byte
	proxy          string
	state          types.CommunicateState
	drm            *drm.DRM
	connectTimeout time.Duration
	receiveTimeout time.Duration
}

// NewCommunicate creates a new Communicate instance
func NewCommunicate(text, voice string, options ...func(*Communicate)) (*Communicate, error) {
	// Default configuration
	config := types.TTSConfig{
		Voice:    voice,
		Rate:     "+0%",
		Volume:   "+0%",
		Pitch:    "+0Hz",
		Boundary: "SentenceBoundary",
	}

	// Create communicator with defaults
	comm := &Communicate{
		config:         config,
		proxy:          "",
		drm:            drm.NewDRM(),
		connectTimeout: 10 * time.Second,
		receiveTimeout: 60 * time.Second,
		state: types.CommunicateState{
			PartialText:        make([]byte, 0),
			OffsetCompensation: 0,
			LastDurationOffset: 0,
			StreamWasCalled:    false,
		},
	}

	// Apply options
	for _, opt := range options {
		opt(comm)
	}

	// Validate and normalize voice
	comm.config.Voice = utils.NormalizeVoiceName(comm.config.Voice)
	if err := comm.validateConfig(); err != nil {
		return nil, err
	}

	// Process text
	cleanText := utils.RemoveIncompatibleCharacters(text)
	comm.texts = utils.SplitTextByByteLength(cleanText, 4096)

	return comm, nil
}

// WithRate sets the speech rate
func WithRate(rate string) func(*Communicate) {
	return func(c *Communicate) { c.config.Rate = rate }
}

// WithVolume sets the speech volume
func WithVolume(volume string) func(*Communicate) {
	return func(c *Communicate) { c.config.Volume = volume }
}

// WithPitch sets the speech pitch
func WithPitch(pitch string) func(*Communicate) {
	return func(c *Communicate) { c.config.Pitch = pitch }
}

// WithBoundary sets the boundary type
func WithBoundary(boundary string) func(*Communicate) {
	return func(c *Communicate) { c.config.Boundary = boundary }
}

// WithProxy sets the proxy
func WithProxy(proxy string) func(*Communicate) {
	return func(c *Communicate) { c.proxy = proxy }
}

// WithTimeouts sets connection and receive timeouts
func WithTimeouts(connect, receive time.Duration) func(*Communicate) {
	return func(c *Communicate) {
		c.connectTimeout = connect
		c.receiveTimeout = receive
	}
}

func (c *Communicate) validateConfig() error {
	// Validate voice format (simplified)
	if c.config.Voice == "" {
		return fmt.Errorf("voice cannot be empty")
	}

	// Validate rate format
	if !strings.HasSuffix(c.config.Rate, "%") {
		return fmt.Errorf("rate must end with %%")
	}

	// Validate volume format
	if !strings.HasSuffix(c.config.Volume, "%") {
		return fmt.Errorf("volume must end with %%")
	}

	// Validate pitch format
	if !strings.HasSuffix(c.config.Pitch, "Hz") {
		return fmt.Errorf("pitch must end with Hz")
	}

	return nil
}

// Stream streams audio and metadata from the service
func (c *Communicate) Stream() (<-chan types.TTSChunk, <-chan error) {
	chunkChan := make(chan types.TTSChunk)
	errChan := make(chan error)

	go func() {
		defer close(chunkChan)
		defer close(errChan)

		if c.state.StreamWasCalled {
			errChan <- fmt.Errorf("stream can only be called once")
			return
		}
		c.state.StreamWasCalled = true

		for _, partialText := range c.texts {
			c.state.PartialText = partialText
			if err := c.streamOnce(chunkChan); err != nil {
				if err.Error() == "turn.end received" {
					// This is expected, just continue to next text chunk
					continue
				}
				errChan <- err
				return
			}
		}
	}()

	return chunkChan, errChan
}

func (c *Communicate) streamOnce(chunkChan chan<- types.TTSChunk) error {
	// Create WebSocket URL
	wsURL := consts.WSSURL + "&ConnectionId=" + utils.GenerateUUID() +
		"&Sec-MS-GEC=" + c.drm.GenerateSecMSGEC() +
		"&Sec-MS-GEC-Version=" + consts.SecMSGECVersion

	// Create dialer
	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = c.connectTimeout
	// Disable compression to match Python's compress=15 which may cause issues
	dialer.EnableCompression = false

	// Add proxy if specified
	if c.proxy != "" {
		if proxyURL, err := url.Parse(c.proxy); err == nil {
			dialer.Proxy = http.ProxyURL(proxyURL)
		}
	}

	// Set headers
	headerMap := c.drm.HeadersWithMUID(consts.WSSHeaders)
	headers := make(http.Header)
	for k, v := range headerMap {
		headers.Set(k, v)
	}

	// Connect to WebSocket
	conn, _, err := dialer.Dial(wsURL, headers)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	// Set read deadline
	conn.SetReadDeadline(time.Now().Add(c.receiveTimeout))

	// Send configuration command
	configCmd := fmt.Sprintf(
		"X-Timestamp:%s\r\n"+
			"Content-Type:application/json; charset=utf-8\r\n"+
			"Path:speech.config\r\n\r\n"+
			"{\"context\":{\"synthesis\":{\"audio\":{\"metadataoptions\":{"+
			"\"sentenceBoundaryEnabled\":\"%s\",\"wordBoundaryEnabled\":\"%s\""+
			"},"+
			"\"outputFormat\":\"audio-24khz-48kbitrate-mono-mp3\""+
			"}}}}\r\n",
		utils.GetJavaScriptDate(),
		strconv.FormatBool(c.config.Boundary != "WordBoundary"),
		strconv.FormatBool(c.config.Boundary == "WordBoundary"),
	)

	if err := conn.WriteMessage(websocket.TextMessage, []byte(configCmd)); err != nil {
		return fmt.Errorf("failed to send config: %w", err)
	}

	// Send SSML request
	escapedText := strings.ReplaceAll(string(c.state.PartialText), "&", "&amp;")
	escapedText = strings.ReplaceAll(escapedText, "<", "&lt;")
	escapedText = strings.ReplaceAll(escapedText, ">", "&gt;")

	ssml := utils.CreateSSML(c.config.Voice, c.config.Rate, c.config.Volume, c.config.Pitch, escapedText)
	ssmlHeaders := utils.CreateSSMLHeaders(utils.GenerateUUID(), utils.GetJavaScriptDate(), ssml)

	if err := conn.WriteMessage(websocket.TextMessage, []byte(ssmlHeaders)); err != nil {
		return fmt.Errorf("failed to send SSML: %w", err)
	}

	// Process responses
	audioWasReceived := false
	for {
		messageType, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				break
			}
			return fmt.Errorf("failed to read message: %w", err)
		}

		conn.SetReadDeadline(time.Now().Add(c.receiveTimeout))

		switch messageType {
		case websocket.TextMessage:
			if err := c.processTextMessage(data, chunkChan); err != nil {
				if err.Error() == "turn.end received" {
					return nil // Exit loop on turn.end
				}
				return err
			}
		case websocket.BinaryMessage:
			if err := c.processBinaryMessage(data, chunkChan); err != nil {
				return err
			}
			audioWasReceived = true
		}
	}

	if !audioWasReceived {
		return fmt.Errorf("no audio was received. please verify that your parameters are correct")
	}

	return nil
}

func (c *Communicate) processTextMessage(data []byte, chunkChan chan<- types.TTSChunk) error {
	// Find the end of headers
	headerEnd := bytes.Index(data, []byte("\r\n\r\n"))
	if headerEnd == -1 {
		return fmt.Errorf("invalid message format")
	}

	headers, _, err := utils.GetHeadersAndData(data, headerEnd)
	if err != nil {
		return err
	}

	path := headers["Path"]
	switch path {
	case "audio.metadata":
		// Parse metadata
		var metadata struct {
			Metadata []struct {
				Type string `json:"Type"`
				Data struct {
					Offset   int64 `json:"Offset"`
					Duration int64 `json:"Duration"`
					Text     struct {
						Text string `json:"Text"`
					} `json:"text"`
				} `json:"Data"`
			} `json:"Metadata"`
		}

		if err := json.Unmarshal(data[headerEnd+4:], &metadata); err != nil {
			return fmt.Errorf("failed to parse metadata: %w", err)
		}

		for _, meta := range metadata.Metadata {
			if meta.Type == "WordBoundary" || meta.Type == "SentenceBoundary" {
				chunk := types.TTSChunk{
					Type:     meta.Type,
					Offset:   meta.Data.Offset + c.state.OffsetCompensation,
					Duration: meta.Data.Duration,
					Text:     strings.ReplaceAll(meta.Data.Text.Text, "&amp;", "&"),
				}
				chunkChan <- chunk
				c.state.LastDurationOffset = chunk.Offset + chunk.Duration
			}
		}
	case "turn.end":
		c.state.OffsetCompensation = c.state.LastDurationOffset + 8750000
		// Signal that we should exit the loop
		return fmt.Errorf("turn.end received")
	case "response", "turn.start":
		// These are expected, just continue
	default:
		return fmt.Errorf("unknown path received: %s", path)
	}

	return nil
}

func (c *Communicate) processBinaryMessage(data []byte, chunkChan chan<- types.TTSChunk) error {
	if len(data) < 2 {
		return fmt.Errorf("binary message too short")
	}

	// First two bytes contain header length
	headerLength := int(data[0])<<8 | int(data[1])
	if headerLength > len(data) {
		return fmt.Errorf("header length exceeds data length")
	}

	headers, audioData, err := utils.GetHeadersAndData(data, headerLength)
	if err != nil {
		return err
	}

	if headers["Path"] != "audio" {
		return fmt.Errorf("unexpected binary path: %s", headers["Path"])
	}

	// Check content type
	contentType := headers["Content-Type"]
	if contentType == "" {
		// No Content-Type is expected at termination of the stream
		if len(audioData) == 0 {
			return nil // continue processing
		}
		// If data is not empty, then this is an error
		return fmt.Errorf("received binary message with no Content-Type, but with data")
	}

	if contentType != "audio/mpeg" {
		return fmt.Errorf("unexpected content type: %s", contentType)
	}

	if len(audioData) == 0 {
		return fmt.Errorf("received binary message, but it is missing audio data")
	}

	chunk := types.TTSChunk{
		Type: "audio",
		Data: audioData,
	}
	chunkChan <- chunk

	return nil
}

// Save saves audio and metadata to files
func (c *Communicate) Save(audioFile string, metadataFile string) error {
	chunkChan, errChan := c.Stream()

	audioFileHandle, err := createFile(audioFile)
	if err != nil {
		return err
	}
	defer audioFileHandle.Close()

	var metadataFileHandle io.WriteCloser
	if metadataFile != "" {
		metadataHandle, err := createFile(metadataFile)
		if err != nil {
			return err
		}
		defer metadataHandle.Close()
		metadataFileHandle = metadataHandle
	}

	for {
		select {
		case chunk, ok := <-chunkChan:
			if !ok {
				return nil
			}
			switch chunk.Type {
			case "audio":
				if _, err := audioFileHandle.Write(chunk.Data); err != nil {
					return fmt.Errorf("failed to write audio: %w", err)
				}
			case "WordBoundary", "SentenceBoundary":
				if metadataFileHandle != nil {
					data, err := json.Marshal(chunk)
					if err != nil {
						return fmt.Errorf("failed to marshal metadata: %w", err)
					}
					if _, err := metadataFileHandle.Write(append(data, '\n')); err != nil {
						return fmt.Errorf("failed to write metadata: %w", err)
					}
				}
			}
		case err := <-errChan:
			return err
		}
	}
}

func createFile(filename string) (*os.File, error) {
	return os.Create(filename)
}
