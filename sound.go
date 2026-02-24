package main

import (
	"bytes"
	_ "embed"
	"io"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/vorbis"
)

//go:embed done.ogg
var doneOgg []byte

var speakerOnce sync.Once

// playSoundCmd returns a tea.Cmd that plays done.ogg in the background.
// It is non-blocking to the TUI — bubbletea runs Cmds in goroutines.
// If enabled is false, it returns nil (no-op).
func playSoundCmd(enabled bool) tea.Cmd {
	if !enabled {
		return nil
	}
	return func() tea.Msg {
		playDoneSound()
		return nil
	}
}

func playDoneSound() {
	streamer, format, err := vorbis.Decode(io.NopCloser(bytes.NewReader(doneOgg)))
	if err != nil {
		return
	}
	defer streamer.Close()

	speakerOnce.Do(func() {
		speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
	})

	done := make(chan struct{})
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		close(done)
	})))
	<-done
}
