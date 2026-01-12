package consts

const (
	// Base URL for Microsoft Edge TTS service
	BaseURL = "speech.platform.bing.com/consumer/speech/synthesize/readaloud"
	// Trusted client token for authentication
	TrustedClientToken = "6A5AA1D4EAFF4E9FB37E23D68491D6F4"

	// WebSocket URL with trusted client token
	WSSURL = "wss://" + BaseURL + "/edge/v1?TrustedClientToken=" + TrustedClientToken
	// Voice list URL with trusted client token
	VoiceListURL = "https://" + BaseURL + "/voices/list?trustedclienttoken=" + TrustedClientToken

	// Default voice
	DefaultVoice = "en-US-EmmaMultilingualNeural"

	// Chromium version for headers
	ChromiumFullVersion  = "143.0.3650.75"
	ChromiumMajorVersion = "143"
	SecMSGECVersion      = "1-" + ChromiumFullVersion
)

var (
	// Base headers for requests
	BaseHeaders = map[string]string{
		"User-Agent":      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/" + ChromiumMajorVersion + ".0.0.0 Safari/537.36 Edg/" + ChromiumMajorVersion + ".0.0.0",
		"Accept-Encoding": "gzip, deflate, br, zstd",
		"Accept-Language": "en-US,en;q=0.9",
	}

	// WebSocket headers
	WSSHeaders = map[string]string{
		"Pragma":        "no-cache",
		"Cache-Control": "no-cache",
		"Origin":        "chrome-extension://jdiccldimpdaibmpdkjnbmckianbfold",
	}

	// Voice list headers
	VoiceHeaders = map[string]string{
		"Authority":        "speech.platform.bing.com",
		"Sec-CH-UA":        `" Not;A Brand";v="99", "Microsoft Edge";v="` + ChromiumMajorVersion + `", "Chromium";v="` + ChromiumMajorVersion + `"`,
		"Sec-CH-UA-Mobile": "?0",
		"Accept":           "*/*",
		"Sec-Fetch-Site":   "none",
		"Sec-Fetch-Mode":   "cors",
		"Sec-Fetch-Dest":   "empty",
	}
)

// Initialize headers with base headers
func init() {
	for k, v := range BaseHeaders {
		WSSHeaders[k] = v
		VoiceHeaders[k] = v
	}
}
