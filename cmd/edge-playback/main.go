package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/urfave/cli/v2"
	"go-edge-tts/pkg/consts"
	"go-edge-tts/pkg/tts"
)

func main() {
	app := &cli.App{
		Name:    "edge-playback",
		Version: "1.0.0",
		Usage:   "Play TTS audio immediately with subtitles using mpv",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "text",
				Aliases:  []string{"t"},
				Usage:    "Text to synthesize and play",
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
				Name:  "proxy",
				Usage: "Proxy URL to use for the request",
			},
		},
		Action: playTTS,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func playTTS(c *cli.Context) error {
	text := c.String("text")
	voice := c.String("voice")
	rate := c.String("rate")
	volume := c.String("volume")
	pitch := c.String("pitch")
	proxy := c.String("proxy")

	// Create temporary files for audio and subtitles
	tempAudio := fmt.Sprintf("/tmp/edge_tts_audio_%d.mp3", time.Now().Unix())
	tempSubtitles := fmt.Sprintf("/tmp/edge_tts_subs_%d.srt", time.Now().Unix())
	defer os.Remove(tempAudio)
	defer os.Remove(tempSubtitles)

	// Create communicator
	comm, err := tts.NewCommunicate(text, voice,
		tts.WithRate(rate),
		tts.WithVolume(volume),
		tts.WithPitch(pitch),
		tts.WithProxy(proxy),
		tts.WithTimeouts(10*time.Second, 60*time.Second),
	)
	if err != nil {
		return fmt.Errorf("failed to create communicator: %w", err)
	}

	// Generate audio and subtitles
	fmt.Printf("Generating TTS for: %s\n", text)
	if err := comm.Save(tempAudio, tempSubtitles); err != nil {
		return fmt.Errorf("failed to generate audio: %w", err)
	}

	// Play with mpv
	if _, err := exec.LookPath("mpv"); err != nil {
		return fmt.Errorf("mpv not found. Please install mpv: %w", err)
	}

	args := []string{tempAudio}
	if _, err := os.Stat(tempSubtitles); err == nil {
		args = append(args, "--sub-file="+tempSubtitles)
	}

	cmd := exec.Command("mpv", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Playing with mpv...\n")
	return cmd.Run()
}
