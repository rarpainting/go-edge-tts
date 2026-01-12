package voices

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go-edge-tts/pkg/consts"
	"go-edge-tts/pkg/drm"
	"go-edge-tts/pkg/types"
)

// ListVoices fetches all available voices from the service
func ListVoices(proxy string) ([]types.Voice, error) {
	d := drm.NewDRM()

	reqURL := consts.VoiceListURL + "&Sec-MS-GEC=" + d.GenerateSecMSGEC() + "&Sec-MS-GEC-Version=" + consts.SecMSGECVersion

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	headers := d.HeadersWithMUID(consts.VoiceHeaders)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Add proxy if provided
	if proxy != "" {
		if proxyURL, err := url.Parse(proxy); err == nil {
			client.Transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		if resp.StatusCode == 403 {
			// Handle DRM error and retry
			d.HandleClientResponseError(nil)
			return ListVoices(proxy)
		}
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var voices []types.Voice
	if err := json.Unmarshal(body, &voices); err != nil {
		return nil, fmt.Errorf("failed to unmarshal voices: %w", err)
	}

	// Ensure VoiceTag and its sub-fields exist
	for i := range voices {
		if voices[i].VoiceTag == nil {
			voices[i].VoiceTag = make(map[string]interface{})
		}
		if _, exists := voices[i].VoiceTag["ContentCategories"]; !exists {
			voices[i].VoiceTag["ContentCategories"] = []string{}
		}
		if _, exists := voices[i].VoiceTag["VoicePersonalities"]; !exists {
			voices[i].VoiceTag["VoicePersonalities"] = []string{}
		}
	}

	return voices, nil
}

// VoicesManager manages voice selection
type VoicesManager struct {
	voices       []types.VoicesManagerVoice
	calledCreate bool
}

// NewVoicesManager creates a new VoicesManager
func NewVoicesManager() *VoicesManager {
	return &VoicesManager{
		voices:       make([]types.VoicesManagerVoice, 0),
		calledCreate: false,
	}
}

// Create initializes the VoicesManager with available voices
func (vm *VoicesManager) Create(proxy string) error {
	voices, err := ListVoices(proxy)
	if err != nil {
		return err
	}

	vm.voices = make([]types.VoicesManagerVoice, len(voices))
	for i, voice := range voices {
		vm.voices[i] = types.VoicesManagerVoice(voice)
		// Add language field
		locale := voice.Locale
		if idx := strings.Index(locale, "-"); idx != -1 {
			vm.voices[i].Language = locale[:idx]
		} else {
			vm.voices[i].Language = locale
		}
	}
	vm.calledCreate = true
	return nil
}

// Find finds voices matching the given criteria
func (vm *VoicesManager) Find(criteria types.VoicesManagerFind) ([]types.VoicesManagerVoice, error) {
	if !vm.calledCreate {
		return nil, fmt.Errorf("VoicesManager.Find() called before VoicesManager.Create()")
	}

	var matches []types.VoicesManagerVoice
	for _, voice := range vm.voices {
		if vm.matchesCriteria(voice, criteria) {
			matches = append(matches, voice)
		}
	}

	return matches, nil
}

func (vm *VoicesManager) matchesCriteria(voice types.VoicesManagerVoice, criteria types.VoicesManagerFind) bool {
	if criteria.Name != "" && voice.Name != criteria.Name {
		return false
	}
	if criteria.ShortName != "" && voice.ShortName != criteria.ShortName {
		return false
	}
	if criteria.Gender != "" && voice.Gender != criteria.Gender {
		return false
	}
	if criteria.Locale != "" && voice.Locale != criteria.Locale {
		return false
	}
	if criteria.Language != "" && voice.Language != criteria.Language {
		return false
	}
	if criteria.VoiceType != "" && voice.VoiceType != criteria.VoiceType {
		return false
	}
	if criteria.Status != "" && voice.Status != criteria.Status {
		return false
	}
	return true
}
