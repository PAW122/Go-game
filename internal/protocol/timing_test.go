package protocol

import "testing"

func TestAnimationAndMusicUseElapsedTime(t *testing.T) {
	const epoch = int64(1700000000000)
	type playback struct {
		frame int
		music float64
	}
	render := func(fps int) playback {
		var result playback
		for i := 0; i <= 3*fps; i++ {
			at := epoch + int64(i)*1000/int64(fps)
			result.frame = AnimationFrame(at, epoch, true)
			result.music = MusicPosition(at, epoch, 2.5)
		}
		return result
	}
	if a, b := render(24), render(144); a != b || a != (playback{frame: 2, music: 0.5}) {
		t.Fatalf("24 FPS playback = %+v, 144 FPS playback = %+v", a, b)
	}
	if MusicPosition(epoch-10, epoch, 2.5) != 0 || AnimationFrame(epoch-10, epoch, false) != 0 {
		t.Fatal("playback started before the session epoch")
	}
}
