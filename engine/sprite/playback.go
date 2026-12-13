package sprite

import "time"

// Playback tracks a clip's current frame using caller-supplied timestamps.
// Its zero value is paused on the first frame.
type Playback struct {
	frame     int
	playing   bool
	anchored  bool
	last      time.Time
	remainder time.Duration
}

// Play starts or resumes a timed clip from the current frame and remainder.
// Untimed clips can be browsed with Step.
func (playback *Playback) Play(clip Clip, now time.Time) {
	if playback.playing || len(clip.Frames) < 2 || clip.FrameMillis <= 0 {
		return
	}
	playback.playing = true
	playback.anchored = true
	playback.last = now
}

// Pause freezes the most recently advanced frame and its remainder.
func (playback *Playback) Pause() {
	playback.playing = false
	playback.anchored = false
}

// IsPlaying reports whether the current clip is playing.
func (playback *Playback) IsPlaying() bool {
	return playback.playing
}

// Reset selects the first frame of a new clip, retaining the play or pause mode.
func (playback *Playback) Reset() {
	playback.frame = 0
	playback.remainder = 0
	playback.anchored = false
}

// FrameIndex returns the selected frame, including manual selections in untimed clips.
func (playback *Playback) FrameIndex(clip Clip) (int, bool) {
	if len(clip.Frames) == 0 {
		return 0, false
	}
	return min(playback.frame, len(clip.Frames)-1), true
}

// Step pauses and moves by a signed number of frames, wrapping at either end.
func (playback *Playback) Step(clip Clip, offset int) {
	playback.Pause()
	playback.remainder = 0
	current, ok := playback.FrameIndex(clip)
	if !ok {
		playback.frame = 0
		return
	}
	count := len(clip.Frames)
	playback.frame = (current + offset%count) % count
	if playback.frame < 0 {
		playback.frame += count
	}
}

// Advance updates the selected frame and preserves any elapsed fraction of a frame.
// A backward timestamp starts a new timing interval at the current frame.
func (playback *Playback) Advance(clip Clip, now time.Time) {
	if len(clip.Frames) < 2 || clip.FrameMillis <= 0 {
		playback.Pause()
		return
	}
	if !playback.playing {
		return
	}
	if !playback.anchored || now.Before(playback.last) {
		playback.last, playback.anchored = now, true
		return
	}
	elapsed := now.Sub(playback.last.Add(-playback.remainder))
	steps := clip.frameSteps(elapsed)
	// This product is bounded by elapsed because steps is its whole-frame quotient.
	playback.remainder = elapsed - time.Duration(steps*clip.FrameMillis)*time.Millisecond
	playback.last = now
	count := len(clip.Frames)
	current := min(playback.frame, count-1)
	playback.frame = (current + int(steps%int64(count))) % count
}
