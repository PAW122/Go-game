package sprite

import (
	"testing"
	"time"
)

func TestClipFrameIndexAt(t *testing.T) {
	clip := Clip{Frames: make([]Frame, 4), FrameMillis: 100}
	for _, test := range []struct {
		elapsed time.Duration
		index   int
	}{
		{-time.Second, 0},
		{0, 0},
		{100*time.Millisecond - time.Nanosecond, 0},
		{100 * time.Millisecond, 1},
		{400 * time.Millisecond, 0},
		{24*time.Hour + 300*time.Millisecond, 3},
	} {
		if index, ok := clip.FrameIndexAt(test.elapsed); !ok || index != test.index {
			t.Errorf("FrameIndexAt(%s) = %d, %t; want %d, true", test.elapsed, index, ok, test.index)
		}
	}
	clip.FrameMillis = 0
	if index, ok := clip.FrameIndexAt(time.Hour); !ok || index != 0 {
		t.Errorf("untimed clip index = %d, %t; want 0, true", index, ok)
	}
	if _, ok := (Clip{}).FrameIndexAt(time.Hour); ok {
		t.Error("empty clip returned a frame")
	}
}

func TestPlaybackCatchesUpAndKeepsSubframeRemainder(t *testing.T) {
	clip := Clip{Frames: make([]Frame, 4), FrameMillis: 100}
	var playback Playback
	start := time.Time{}
	playback.Play(clip, start)
	for _, elapsed := range []time.Duration{
		5*time.Second + 2500*time.Microsecond,
		5*time.Second + 100*time.Millisecond - time.Nanosecond,
		5*time.Second + 100*time.Millisecond,
	} {
		playback.Advance(clip, start.Add(elapsed))
		want, _ := clip.FrameIndexAt(elapsed)
		if got, ok := playback.FrameIndex(clip); !ok || got != want {
			t.Errorf("after advancing to %s: index = %d, %t; want %d, true", elapsed, got, ok, want)
		}
	}
}

func TestPlaybackPauseKeepsVisibleFrameAndProgress(t *testing.T) {
	clip := Clip{Frames: make([]Frame, 3), FrameMillis: 100}
	var playback Playback
	start := time.UnixMilli(12000)
	playback.Play(clip, start)
	playback.Advance(clip, start.Add(175*time.Millisecond))
	playback.Pause()
	resume := start.Add(time.Hour)
	playback.Advance(clip, resume)
	if index, _ := playback.FrameIndex(clip); playback.IsPlaying() || index != 1 {
		t.Fatalf("paused playback = frame %d, playing %t; want frame 1, paused", index, playback.IsPlaying())
	}
	playback.Play(clip, resume)
	playback.Advance(clip, resume.Add(25*time.Millisecond-time.Nanosecond))
	if index, _ := playback.FrameIndex(clip); index != 1 {
		t.Fatalf("resumed frame advanced early to %d", index)
	}
	playback.Advance(clip, resume.Add(25*time.Millisecond))
	if index, _ := playback.FrameIndex(clip); !playback.IsPlaying() || index != 2 {
		t.Fatalf("resumed playback = frame %d, playing %t; want frame 2, playing", index, playback.IsPlaying())
	}
}

func TestPlaybackStepWrapsAndStops(t *testing.T) {
	clip := Clip{Frames: make([]Frame, 4), FrameMillis: 100}
	var playback Playback
	start := time.UnixMilli(12000)
	playback.Play(clip, start)
	playback.Advance(clip, start.Add(80*time.Millisecond))
	playback.Step(clip, -1)
	if index, _ := playback.FrameIndex(clip); playback.IsPlaying() || index != 3 {
		t.Fatalf("previous step = frame %d, playing %t; want frame 3, paused", index, playback.IsPlaying())
	}
	playback.Step(clip, 2)
	if index, _ := playback.FrameIndex(clip); index != 1 {
		t.Fatalf("forward step = frame %d; want frame 1", index)
	}
	playback.Play(clip, start)
	playback.Advance(clip, start.Add(99*time.Millisecond))
	if index, _ := playback.FrameIndex(clip); index != 1 {
		t.Fatalf("explicit step carried over the old frame's elapsed time to frame %d", index)
	}
	untimed := Clip{Frames: make([]Frame, 3)}
	playback.Step(untimed, -2)
	playback.Play(untimed, start)
	if index, _ := playback.FrameIndex(untimed); playback.IsPlaying() || index != 2 {
		t.Fatalf("untimed clip = frame %d, playing %t; want frame 2, paused", index, playback.IsPlaying())
	}
}
