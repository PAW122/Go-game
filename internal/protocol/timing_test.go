package protocol

import "testing"

func TestMusicLoopsFromTheSessionEpoch(t *testing.T) {
	const epoch = int64(1700000000000)
	if got := MusicPosition(epoch+3000, epoch, 2.5); got != 0.5 {
		t.Fatalf("music position = %v, want 0.5", got)
	}
	if MusicPosition(epoch-10, epoch, 2.5) != 0 {
		t.Fatal("music started before the session epoch")
	}
}
