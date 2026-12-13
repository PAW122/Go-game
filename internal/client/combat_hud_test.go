package client

import (
	"math"
	"testing"
	"time"

	"game/internal/gameclient"
	"game/internal/protocol"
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

func TestHotbarRecoveryUsesDungeonTime(t *testing.T) {
	start := time.UnixMilli(10_000)
	cooldown := hotbarCooldown{item: protocol.ItemSpear, started: start, duration: 400 * time.Millisecond}
	clock := protocol.DungeonClock{PausedAt: 10_200}
	for _, test := range []struct {
		name string
		now  time.Time
		want float32
	}{
		{"before", start.Add(-time.Millisecond), 0},
		{"start", start, 0},
		{"paused", time.UnixMilli(clock.Time(90_000)), 0.5},
		{"ready", start.Add(400 * time.Millisecond), 1},
		{"elapsed", start.Add(time.Second), 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := cooldown.progress(test.now); got != test.want {
				t.Errorf("cooldown recovery = %g, want %g", got, test.want)
			}
		})
	}
}

func TestHotbarRecoverySynchronizesConfirmedAttack(t *testing.T) {
	g := game{dungeonFloor: &protocol.DungeonFloor{Level: 1}, onlineState: gameclient.OnlineSnapshot{
		ID: "local", WeaponActions: map[string]gameclient.DungeonWeaponAction{
			"local": {Item: protocol.ItemSpear, At: 10_020},
		},
	}}
	g.itemCooldown = hotbarCooldown{item: protocol.ItemSpear, started: time.UnixMilli(10_000), duration: 400 * time.Millisecond}
	g.syncHotbarCooldown()
	stats, _ := protocol.Weapon(protocol.ItemSpear)
	if g.itemCooldown.started.UnixMilli() != 10_020 || g.itemCooldown.duration != stats.Cooldown {
		t.Fatalf("cooldown did not use the accepted attack: %+v", g.itemCooldown)
	}
	g.itemCooldown = hotbarCooldown{item: protocol.ItemPistol, started: time.UnixMilli(10_050), duration: time.Second}
	g.syncHotbarCooldown()
	if g.itemCooldown.item != protocol.ItemPistol {
		t.Fatal("an earlier attack acknowledgment replaced a newer cooldown")
	}
}

func TestGameplayCursorYieldsToMenus(t *testing.T) {
	g := game{zone: protocol.WorldLobby}
	if g.gameplayCursorActive() {
		t.Fatal("the lobby shows a crosshair")
	}
	g.zone = protocol.WorldPractice
	if !g.gameplayCursorActive() {
		t.Fatal("the practice map has no crosshair")
	}
	g.dungeonFloor = &protocol.DungeonFloor{Level: 2}
	g.zone = protocol.DungeonWorld(2)
	g.onlineState = gameclient.OnlineSnapshot{Combat: &protocol.DungeonCombat{Vitals: protocol.DefaultVitals()}}
	if !g.gameplayCursorActive() {
		t.Fatal("active dungeon play has no crosshair")
	}
	for name, blocks := range map[string]*bool{"inventory": &g.inventoryOpen, "shop": &g.dungeonShopOpen, "chat": &g.chatOpen} {
		*blocks = true
		if g.gameplayCursorActive() {
			t.Errorf("opening %s did not restore the system pointer", name)
		}
		*blocks = false
	}
	g.pause.Open()
	if g.gameplayCursorActive() {
		t.Error("the pause menu did not restore the system pointer")
	}
	g.pause.Close()
	g.onlineState.Combat.Vitals.HP = 0
	if g.gameplayCursorActive() {
		t.Error("the ghost shows a crosshair")
	}
}
