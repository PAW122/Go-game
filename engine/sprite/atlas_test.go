package sprite

import (
	"testing"
	"time"
)

func TestClipFrameAtLoopsAtTheFrameBoundaries(t *testing.T) {
	first := Frame{}
	second := Frame{HasGrip: true}
	clip := Clip{Frames: []Frame{first, second}, FrameMillis: 100}

	for _, test := range []struct {
		elapsed time.Duration
		want    Frame
	}{
		{-time.Millisecond, first},
		{0, first},
		{99 * time.Millisecond, first},
		{100 * time.Millisecond, second},
		{200 * time.Millisecond, first},
		{500 * time.Millisecond, second},
	} {
		if got, ok := clip.FrameAt(test.elapsed); !ok || got != test.want {
			t.Errorf("FrameAt(%s) = %+v, %t; want %+v, true", test.elapsed, got, ok, test.want)
		}
	}
}

func TestClipFrameAtHandlesStaticAndEmptyClips(t *testing.T) {
	first := Frame{HasGrip: true}
	clip := Clip{Frames: []Frame{first, {}}}
	if got, ok := clip.FrameAt(time.Second); !ok || got != first {
		t.Errorf("static clip frame = %+v, %t; want %+v, true", got, ok, first)
	}
	if _, ok := (Clip{}).FrameAt(time.Second); ok {
		t.Error("empty clip returned a frame")
	}
}
