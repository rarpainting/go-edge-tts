package types

// TTSConfig represents the TTS configuration
type TTSConfig struct {
	Voice    string `json:"voice"`
	Rate     string `json:"rate"`
	Volume   string `json:"volume"`
	Pitch    string `json:"pitch"`
	Boundary string `json:"boundary"`
}

// TTSChunk represents a chunk of TTS data
type TTSChunk struct {
	Type     string `json:"type"`
	Offset   int64  `json:"offset,omitempty"`
	Duration int64  `json:"duration,omitempty"`
	Text     string `json:"text,omitempty"`
	Data     []byte `json:"data,omitempty"`
}

// CommunicateState represents the communication state
type CommunicateState struct {
	PartialText        []byte `json:"partial_text"`
	OffsetCompensation int64  `json:"offset_compensation"`
	LastDurationOffset int64  `json:"last_duration_offset"`
	StreamWasCalled    bool   `json:"stream_was_called"`
}

// Voice represents a TTS voice
type Voice struct {
	Name                string                 `json:"Name"`
	DisplayName         string                 `json:"DisplayName"`
	LocalName           string                 `json:"LocalName"`
	ShortName           string                 `json:"ShortName"`
	Gender              string                 `json:"Gender"`
	Locale              string                 `json:"Locale"`
	SampleRateHertz     int                    `json:"SampleRateHertz"`
	VoiceType           string                 `json:"VoiceType"`
	Status              string                 `json:"Status"`
	WordsPerMinute      interface{}            `json:"WordsPerMinute"`
	StyleList           []string               `json:"StyleList"`
	RolePlayList        []string               `json:"RolePlayList"`
	VoicePersonalities  []string               `json:"VoicePersonalities"`
	FeedbackScoreScalar interface{}            `json:"FeedbackScoreScalar"`
	EffectIds           []string               `json:"EffectIds"`
	VoiceTag            map[string]interface{} `json:"VoiceTag"`
	Language            string                 `json:"Language"`
}

// VoicesManagerVoice represents a voice in the voices manager
type VoicesManagerVoice Voice

// VoicesManagerFind represents search criteria for finding voices
type VoicesManagerFind struct {
	Name      string
	ShortName string
	Gender    string
	Locale    string
	Language  string
	VoiceType string
	Status    string
}
