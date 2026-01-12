package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v2"
	"go-edge-tts/pkg/consts"
	"go-edge-tts/pkg/tts"
	"go-edge-tts/pkg/voices"
)

func main() {
	app := &cli.App{
		Name:    "edge-tts",
		Version: "1.0.0",
		Usage:   "Microsoft Edge's online text-to-speech service in Go",
		Commands: []*cli.Command{
			{
				Name:  "list-voices",
				Usage: "List all available voices",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "proxy",
						Usage: "Proxy URL to use for the request",
					},
				},
				Action: listVoices,
			},
			{
				Name:  "tts",
				Usage: "Generate speech from text",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "text",
						Aliases:  []string{"t"},
						Usage:    "Text to synthesize",
						Required: true,
					},
					&cli.StringFlag{
						Name:    "voice",
						Aliases: []string{"v"},
						Usage:   "Voice to use for synthesis",
						Value:   consts.DefaultVoice,
					},
					&cli.StringFlag{
						Name:  "rate",
						Usage: "Speech rate (e.g., +50%, -50%)",
						Value: "+0%",
					},
					&cli.StringFlag{
						Name:  "volume",
						Usage: "Speech volume (e.g., +50%, -50%)",
						Value: "+0%",
					},
					&cli.StringFlag{
						Name:  "pitch",
						Usage: "Speech pitch (e.g., +50Hz, -50Hz)",
						Value: "+0Hz",
					},
					&cli.StringFlag{
						Name:  "boundary",
						Usage: "Boundary type (WordBoundary or SentenceBoundary)",
						Value: "SentenceBoundary",
					},
					&cli.StringFlag{
						Name:    "write-media",
						Aliases: []string{"m"},
						Usage:   "Output audio file path",
					},
					&cli.StringFlag{
						Name:    "write-subtitles",
						Aliases: []string{"s"},
						Usage:   "Output subtitles file path",
					},
					&cli.StringFlag{
						Name:  "proxy",
						Usage: "Proxy URL to use for the request",
					},
				},
				Action: generateTTS,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func listVoices(c *cli.Context) error {
	proxy := c.String("proxy")

	voiceList, err := voices.ListVoices(proxy)
	if err != nil {
		return fmt.Errorf("failed to list voices: %w", err)
	}

	// Print table header
	fmt.Printf("%-35s %-8s %-20s %-40s\n", "Name", "Gender", "Locale", "ContentCategories")
	fmt.Println(strings.Repeat("-", 105))

	for _, voice := range voiceList {
		contentCategories := ""
		if voice.VoiceTag["ContentCategories"] != nil {
			if categories, ok := voice.VoiceTag["ContentCategories"].([]string); ok && len(categories) > 0 {
				contentCategories = strings.Join(categories, ", ")
			}
		}

		fmt.Printf("%-35s %-8s %-20s %-40s\n",
			voice.Name,
			voice.Gender,
			voice.Locale,
			contentCategories)
	}

	return nil
}

func generateTTS(c *cli.Context) error {
	text := c.String("text")
	voice := c.String("voice")
	rate := c.String("rate")
	volume := c.String("volume")
	pitch := c.String("pitch")
	boundary := c.String("boundary")
	audioFile := c.String("write-media")
	subtitleFile := c.String("write-subtitles")
	proxy := c.String("proxy")

	// Create communicator with options
	comm, err := tts.NewCommunicate(text, voice,
		tts.WithRate(rate),
		tts.WithVolume(volume),
		tts.WithPitch(pitch),
		tts.WithBoundary(boundary),
		tts.WithProxy(proxy),
		tts.WithTimeouts(10*time.Second, 60*time.Second),
	)
	if err != nil {
		return fmt.Errorf("failed to create communicator: %w", err)
	}

	if audioFile != "" || subtitleFile != "" {
		// Save to files
		if err := comm.Save(audioFile, subtitleFile); err != nil {
			return fmt.Errorf("failed to save audio/metadata: %w", err)
		}

		if audioFile != "" {
			fmt.Printf("Audio saved to: %s\n", audioFile)
		}
		if subtitleFile != "" {
			fmt.Printf("Subtitles saved to: %s\n", subtitleFile)
		}
	} else {
		// Stream to stdout (just print metadata info for now)
		fmt.Printf("Streaming TTS for: %s\n", text)
		fmt.Printf("Voice: %s\n", voice)
		fmt.Printf("Rate: %s, Volume: %s, Pitch: %s\n", rate, volume, pitch)
		fmt.Printf("Boundary: %s\n", boundary)

		chunkChan, errChan := comm.Stream()

		chunkCount := 0
		audioBytes := 0

		for {
			select {
			case chunk, ok := <-chunkChan:
				if !ok {
					fmt.Printf("\nCompleted. Generated %d chunks, %d audio bytes\n", chunkCount, audioBytes)
					return nil
				}

				chunkCount++
				if chunk.Type == "audio" {
					audioBytes += len(chunk.Data)
				} else if chunk.Type == "WordBoundary" || chunk.Type == "SentenceBoundary" {
					fmt.Printf("\n%s: %s (offset: %d, duration: %d)", chunk.Type, chunk.Text, chunk.Offset, chunk.Duration)
				}

			case err := <-errChan:
				return fmt.Errorf("stream error: %w", err)
			}
		}
	}

	return nil
}
