package client

import (
	"math"
	"testing"
)

func TestHeldItemStaysUprightAndPointsAtAim(t *testing.T) {
	for _, angle := range []float32{-179, -135, -90, -45, 0, 45, 90, 135, 180} {
		rotation, facingLeft := uprightItemRotation(angle)
		if rotation < -90 || rotation > 90 {
			t.Errorf("aim %v uses upside-down rotation %v", angle, rotation)
		}
		direction := float64(rotation)
		if facingLeft {
			direction += 180
		}
		if difference := math.Remainder(direction-float64(angle), 360); difference != 0 {
			t.Errorf("aim %v points the sprite at %v", angle, direction)
		}
	}
}
