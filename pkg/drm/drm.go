package drm

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"

	"go-edge-tts/pkg/consts"
)

const (
	// Windows epoch offset (1601-01-01 to 1970-01-01 in seconds)
	WindowsEpoch = 11644473600
	// Seconds to nanoseconds
	SecondsToNanoseconds = 1e9
	// Nanoseconds to 100-nanosecond intervals
	NanosecondsToHundredNanos = 100
)

var (
	clockSkewSeconds float64 = 0
)

// DRM handles DRM-related functionality for Microsoft Edge TTS
type DRM struct {
	muid string
}

// NewDRM creates a new DRM instance
func NewDRM() *DRM {
	return &DRM{
		muid: generateMUID(),
	}
}

// generateMUID generates a Microsoft Unique ID
func generateMUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}

// getUnixTimestamp gets current Unix timestamp with clock skew correction
func getUnixTimestamp() float64 {
	return float64(time.Now().Unix()) + clockSkewSeconds
}

// GenerateSecMSGEC generates the Sec-MS-GEC header value
func (d *DRM) GenerateSecMSGEC() string {
	// Get current timestamp in Unix format with clock skew correction
	ticks := getUnixTimestamp()

	// Switch to Windows file time epoch (1601-01-01 00:00:00 UTC)
	ticks += WindowsEpoch

	// Round down to the nearest 5 minutes (300 seconds)
	ticks = math.Floor(ticks/300) * 300

	// Convert ticks to 100-nanosecond intervals (Windows file time format)
	ticks64 := int64(ticks * SecondsToNanoseconds / NanosecondsToHundredNanos)

	// Create string to hash by concatenating ticks and trusted client token
	strToHash := fmt.Sprintf("%d%s", ticks64, consts.TrustedClientToken)

	// Compute SHA256 hash and return uppercased hex digest
	hash := sha256.Sum256([]byte(strToHash))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// HeadersWithMUID adds MUID to headers as Cookie
func (d *DRM) HeadersWithMUID(headers map[string]string) map[string]string {
	result := make(map[string]string)
	for k, v := range headers {
		result[k] = v
	}
	// Add MUID as Cookie header like the Python version
	result["Cookie"] = fmt.Sprintf("muid=%s;", d.muid)
	return result
}

// HandleClientResponseError handles 403 errors from the service
func (d *DRM) HandleClientResponseError(err error) error {
	// In a real implementation, this would handle clock skew based on server date
	// For now, we'll just generate a new MUID and retry
	d.muid = generateMUID()
	return nil
}

// parseRFC2616Date parses an RFC 2616 date string into a Unix timestamp
func parseRFC2616Date(dateStr string) (float64, error) {
	// Simplified parsing for common formats
	layouts := []string{
		"Mon, 02 Jan 2006 15:04:05 MST",
		"Monday, 02-Jan-06 15:04:05 MST",
		"Mon Jan 2 15:04:05 2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return float64(t.Unix()), nil
		}
	}

	return 0, fmt.Errorf("unable to parse date: %s", dateStr)
}

// adjustClockSkew adjusts the clock skew based on server date
func adjustClockSkew(serverDateStr string) error {
	serverDate, err := parseRFC2616Date(serverDateStr)
	if err != nil {
		return err
	}

	clientDate := getUnixTimestamp()
	clockSkewSeconds += serverDate - clientDate
	return nil
}

// GetClockSkew returns current clock skew
func GetClockSkew() float64 {
	return clockSkewSeconds
}
