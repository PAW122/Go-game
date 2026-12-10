package server

import (
	"image/png"
	"os"
	"testing"

	"game/internal/protocol"
)

func TestProjectileHitboxesMatchEnemySprites(t *testing.T) {
	for _, kind := range []string{protocol.EnemySkeleton, protocol.EnemySlime} {
		t.Run(kind, func(t *testing.T) {
			file, err := os.Open("../assets/dungeon/enemies/" + kind + ".png")
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			sprite, err := png.Decode(file)
			if err != nil {
				t.Fatal(err)
			}

			width, height := protocol.EnemySpriteDimensions(kind)
			bounds := sprite.Bounds()
			if bounds.Dy() != height || bounds.Dx()%width != 0 {
				t.Fatalf("sprite rectangle %v does not match %d×%d frames", bounds, width, height)
			}
			const scale = protocol.EnemySpriteScale
			center := combatPoint{100, 100}
			left := center.x - float64(width*scale)/2
			top := center.y + protocol.EnemySpriteBottomOffset - float64(height*scale)
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					opaque := false
					for frame := 0; frame < bounds.Dx()/width; frame++ {
						_, _, _, alpha := sprite.At(bounds.Min.X+frame*width+x, bounds.Min.Y+y).RGBA()
						opaque = opaque || alpha > 0x7fff
					}
					// The ray starts inside the pixel and cannot reach an adjacent pixel.
					projectile := dungeonProjectile{
						from:      combatPoint{left + (float64(x)+0.5)*scale, top + (float64(y)+0.5)*scale},
						direction: combatPoint{x: 1}, reach: 0.5,
					}
					hit := projectileEnemyDistance(projectile, kind, center) < projectile.reach
					if hit != opaque {
						t.Errorf("pixel (%d, %d) has opacity %t and hitbox %t", x, y, opaque, hit)
					}
				}
			}
		})
	}
}
