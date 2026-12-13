package client

import (
	"image/color"
	"image/png"
	"math"
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestPlayerSpriteCatalogUsesVisibleHandsInLiveFrames(t *testing.T) {
	file, err := os.Open("../../assets/Characters/Basic Charakter Spritesheet.png")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	atlas, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	clips := playerSpriteClips()
	if len(clips) != 8 {
		t.Fatalf("got %d player clips, want idle and walk in four directions", len(clips))
	}
	glove := color.NRGBA{R: 221, G: 213, B: 222, A: 255}
	for direction, name := range []string{"down", "up", "left", "right"} {
		for phase, animation := range []string{"Idle", "Walk"} {
			clip := clips[direction*2+phase]
			wantName := animation + " / " + name
			wantFrames := 2 + phase*2
			if clip.Name != wantName || len(clip.Frames) != wantFrames || clip.FrameMillis <= 0 {
				t.Fatalf("got %q with %d frames at %d ms, want %q with %d timed frames", clip.Name, len(clip.Frames), clip.FrameMillis, wantName, wantFrames)
			}
			for index, frame := range clip.Frames {
				elapsed := int64(index)*clip.FrameMillis + clip.FrameMillis - 1
				if liveIndex := playerAnimationFrame(direction, phase == 1, elapsed, 0); liveIndex != index || playerSpriteFrame(direction, liveIndex) != frame {
					t.Fatalf("clip %q frame %d differs from live animation at %d ms", clip.Name, index, elapsed)
				}
				x, y := int(frame.Source.X+frame.Grip.X), int(frame.Source.Y+frame.Grip.Y)
				if actual := color.NRGBAModel.Convert(atlas.At(x, y)); !frame.HasGrip || actual != glove {
					t.Fatalf("clip %q frame %d grip points at pixel %v instead of glove %v", clip.Name, index, actual, glove)
				}
			}
			if actual := playerAnimationFrame(direction, phase == 1, int64(wantFrames)*clip.FrameMillis, 0); actual != 0 {
				t.Fatalf("live animation for %q should loop at clip duration, got frame %d", clip.Name, actual)
			}
		}
	}
}

func TestPlayerAnimationUsesNetworkElapsedTime(t *testing.T) {
	const epoch = int64(1700000000000)
	sample := func(fps int64) int {
		frame := 0
		for i := int64(0); i <= 3*fps; i++ {
			at := epoch + i*1000/fps
			frame = playerAnimationFrame(0, true, at, epoch)
		}
		return frame
	}
	if slower, faster := sample(24), sample(144); slower != 2 || faster != slower {
		t.Fatalf("frame at 24 FPS = %d, at 144 FPS = %d, want frame 2", slower, faster)
	}
	if frame := playerAnimationFrame(0, false, epoch-1, epoch); frame != 0 {
		t.Fatalf("frame before animation epoch = %d, want frame 0", frame)
	}
}

func TestPlayerSpriteGripFollowsPivotScaleAndRotation(t *testing.T) {
	frame := playerSpriteFrame(2, 3)
	destination := rl.NewRectangle(120, 90, 96, 48)
	if origin := frame.PointToDestination(frame.Pivot, destination, 90); origin != (rl.Vector2{X: 120, Y: 90}) {
		t.Fatalf("pivot moved away from destination origin: %v", origin)
	}
	actual := frame.PointToDestination(frame.Grip, destination, 90)
	if math.Abs(float64(actual.X-124)) > .001 || math.Abs(float64(actual.Y-89)) > .001 {
		t.Fatalf("got grip %v, want (124,89), using 2x horizontal scale and a clockwise quarter-turn", actual)
	}
}
