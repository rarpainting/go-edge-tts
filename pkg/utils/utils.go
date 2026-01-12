package utils

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// GenerateUUID generates a UUID without dashes
func GenerateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// RemoveIncompatibleCharacters removes characters not supported by the service
func RemoveIncompatibleCharacters(text string) string {
	result := []rune(text)
	for i, char := range result {
		code := int(char)
		if (0 <= code && code <= 8) || (11 <= code && code <= 12) || (14 <= code && code <= 31) {
			result[i] = ' '
		}
	}
	return string(result)
}

// SplitTextByByteLength splits text into chunks by byte length
func SplitTextByByteLength(text string, maxBytes int) [][]byte {
	textBytes := []byte(text)
	var chunks [][]byte

	for len(textBytes) > maxBytes {
		splitAt := findLastNewlineOrSpace(textBytes, maxBytes)
		if splitAt < 0 {
			splitAt = findSafeUTF8SplitPoint(textBytes, maxBytes)
		}
		splitAt = adjustSplitPointForXMLEntity(textBytes, splitAt)

		if splitAt < 0 {
			panic("Maximum byte length is too small or invalid text structure")
		}

		chunk := bytes.TrimSpace(textBytes[:splitAt])
		if len(chunk) > 0 {
			chunks = append(chunks, chunk)
		}

		if splitAt > 0 {
			textBytes = textBytes[splitAt:]
		} else {
			textBytes = textBytes[1:]
		}
	}

	remaining := bytes.TrimSpace(textBytes)
	if len(remaining) > 0 {
		chunks = append(chunks, remaining)
	}

	return chunks
}

func findLastNewlineOrSpace(text []byte, limit int) int {
	if idx := bytes.LastIndex(text[:limit], []byte("\n")); idx >= 0 {
		return idx
	}
	return bytes.LastIndex(text[:limit], []byte(" "))
}

func findSafeUTF8SplitPoint(text []byte, maxBytes int) int {
	splitAt := maxBytes
	if splitAt > len(text) {
		splitAt = len(text)
	}

	for splitAt > 0 {
		if utf8.FullRune(text[:splitAt]) {
			return splitAt
		}
		splitAt--
	}

	return 0
}

func adjustSplitPointForXMLEntity(text []byte, splitAt int) int {
	for splitAt > 0 && bytes.Contains(text[:splitAt], []byte("&")) {
		ampIndex := bytes.LastIndex(text[:splitAt], []byte("&"))
		if semicolonIndex := bytes.Index(text[ampIndex:splitAt], []byte(";")); semicolonIndex >= 0 {
			break
		}
		splitAt = ampIndex
	}
	return splitAt
}

// CreateSSML creates SSML from text and configuration
func CreateSSML(voice, rate, volume, pitch, escapedText string) string {
	return fmt.Sprintf(
		"<speak version='1.0' xmlns='http://www.w3.org/2001/10/synthesis' xml:lang='en-US'>"+
			"<voice name='%s'>"+
			"<prosody pitch='%s' rate='%s' volume='%s'>"+
			"%s"+
			"</prosody>"+
			"</voice>"+
			"</speak>",
		voice, pitch, rate, volume, escapedText,
	)
}

// GetJavaScriptDate returns a JavaScript-style date string
func GetJavaScriptDate() string {
	return fmt.Sprintf("Mon Jan 12 2026 00:00:00 GMT+0000 (Coordinated Universal Time)")
}

// CreateSSMLHeaders creates headers for SSML requests
func CreateSSMLHeaders(requestID, timestamp, ssml string) string {
	return fmt.Sprintf(
		"X-RequestId:%s\r\n"+
			"Content-Type:application/ssml+xml\r\n"+
			"X-Timestamp:%sZ\r\n"+
			"Path:ssml\r\n\r\n"+
			"%s",
		requestID, timestamp, ssml,
	)
}

// GetHeadersAndData parses headers and data from websocket message
func GetHeadersAndData(data []byte, headerLength int) (map[string]string, []byte, error) {
	if headerLength >= len(data) {
		return nil, nil, fmt.Errorf("header length exceeds data length")
	}

	headers := make(map[string]string)
	headerLines := bytes.Split(data[:headerLength], []byte("\r\n"))
	for _, line := range headerLines {
		parts := bytes.SplitN(line, []byte(":"), 2)
		if len(parts) == 2 {
			headers[string(bytes.TrimSpace(parts[0]))] = string(bytes.TrimSpace(parts[1]))
		}
	}

	return headers, data[headerLength+2:], nil
}

// NormalizeVoiceName converts voice name to Microsoft format
func NormalizeVoiceName(voice string) string {
	// Check if it's already in Microsoft format
	if strings.HasPrefix(voice, "Microsoft Server Speech Text to Speech Voice") {
		return voice
	}

	// Convert from short format like "en-US-EmmaMultilingualNeural"
	re := regexp.MustCompile(`^([a-z]{2,})-([A-Z]{2,})-(.+Neural)$`)
	matches := re.FindStringSubmatch(voice)
	if matches == nil {
		return voice
	}

	lang := matches[1]
	region := matches[2]
	name := matches[3]

	if idx := strings.Index(name, "-"); idx != -1 {
		region = fmt.Sprintf("%s-%s", region, name[:idx])
		name = name[idx+1:]
	}

	return fmt.Sprintf("Microsoft Server Speech Text to Speech Voice (%s-%s, %s)", lang, region, name)
}
