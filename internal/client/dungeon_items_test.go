package client

import (
	"testing"

	"game/internal/gameclient"
	"game/internal/protocol"
	"game/internal/worldmap"
)

func TestNearbyDungeonItemChoosesReachableLandedDrop(t *testing.T) {
	const now = 1000
	floor := &protocol.DungeonFloor{Width: 4, Height: 1, Tiles: "..#."}
	combat := &protocol.DungeonCombat{
		Vitals: protocol.DefaultVitals(),
		ItemDrops: []protocol.DungeonItemDrop{
			{ID: 1, X: 26, Y: 8},
			{ID: 2, X: 17, Y: 8, ChestAt: now - 1},
			{ID: 3, X: 50, Y: 8},
		},
	}
	g := game{
		dungeonFloor: floor,
		world:        worldmap.Map{Width: floor.Width, Height: floor.Height, Collision: []string{"@", "@", "#", "@"}},
		onlineState:  gameclient.OnlineSnapshot{Room: "room", ServerNow: now, Combat: combat, RoomReady: true},
	}
	g.playerDest.X, g.playerDest.Y = 18, 8
	drop, found := g.nearbyDungeonItem()
	if !found || drop.ID != 1 {
		t.Fatalf("expected the nearest landed item, got %+v", drop)
	}
	g.playerDest.X = 30
	combat.ItemDrops = combat.ItemDrops[2:]
	if _, found := g.nearbyDungeonItem(); found {
		t.Fatal("an item within range but across a wall was selectable")
	}
	g.playerDest.X = 48
	combat.Vitals.HP = 0
	if _, found := g.nearbyDungeonItem(); found {
		t.Fatal("a ghost could select a nearby item")
	}
}
