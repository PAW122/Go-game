package client

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestGameAssetCatalogFramesFitSourceTextures(t *testing.T) {
	var g game
	for _, entry := range g.assetTextures() {
		t.Run(entry.name, func(t *testing.T) {
			path := filepath.Join("..", "..", entry.path)
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()

			dimensions, err := png.DecodeConfig(file)
			if err != nil {
				t.Fatal(err)
			}
			entry.texture.Width, entry.texture.Height = int32(dimensions.Width), int32(dimensions.Height)
			clips := g.assetClips(entry.texture)
			if len(clips) == 0 {
				t.Fatal("texture has no preview")
			}
			for _, clip := range clips {
				if len(clip.Frames) == 0 {
					t.Errorf("clip %q has no frames", clip.Name)
				}
				for _, frame := range clip.Frames {
					source := frame.Source
					if source.X < 0 || source.Y < 0 || source.Width <= 0 || source.Height <= 0 ||
						source.X+source.Width > float32(dimensions.Width) || source.Y+source.Height > float32(dimensions.Height) {
						t.Errorf("clip %q frame %+v is outside its %dx%d atlas", clip.Name, source, dimensions.Width, dimensions.Height)
					}
				}
			}
		})
	}
}
