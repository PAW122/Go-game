package dungeon

import (
	"slices"
	"strings"
	"testing"

	"game/internal/protocol"
)

func TestCrateWallsAreDeterministicAndLeaveRoutesOpen(t *testing.T) {
	for seed := int64(-20); seed < 80; seed++ {
		for level := 1; level <= 2; level++ {
			solo := Generate(seed, level)
			party := GenerateForParty(seed, level, 10)
			if len(party.Crates) < 3 || !slices.Equal(solo.Crates, party.Crates) || !party.Valid() {
				t.Fatalf("seed %d floor %d: missing or invalid crate walls", seed, level)
			}
			if len(party.Enemies) < 96 {
				t.Fatalf("seed %d floor %d: formations left room for only %d enemies", seed, level, len(party.Enemies))
			}
			terrain := []byte(party.Tiles)
			occupied := make(map[protocol.Tile]bool, len(party.Crates))
			for _, tile := range party.Crates {
				if nearTile(tile, party.Spawn, 4) || nearTile(tile, party.Exit, 4) {
					t.Fatalf("seed %d floor %d: crate on portal area at %+v", seed, level, tile)
				}
				terrain[tile.Row*party.Width+tile.Column] = '#'
				occupied[tile] = true
			}
			var shapeCounts [len(cratePatterns)]int
			formations := 0
			grandHallFormations, centeredRectangle := 0, false
			for start := range occupied {
				if !occupied[start] {
					continue
				}
				occupied[start] = false
				wall := []protocol.Tile{start}
				for cursor := 0; cursor < len(wall); cursor++ {
					for _, direction := range directions {
						next := protocol.Tile{
							Column: wall[cursor].Column + direction.Column, Row: wall[cursor].Row + direction.Row,
						}
						if occupied[next] {
							occupied[next] = false
							wall = append(wall, next)
						}
					}
				}
				bounds := crateFormationBounds(wall)
				shape, found := classifyCrateFormation(len(wall), bounds.width, bounds.height)
				if !found {
					t.Fatalf("seed %d floor %d: unexpected formation %v", seed, level, wall)
				}
				shapeCounts[shape]++
				formations++
				for _, area := range party.Rooms {
					if min(area.Width, area.Height) >= 26 && area.Contains(bounds.center()) {
						grandHallFormations++
						center := protocol.Tile{Column: area.Column + area.Width/2, Row: area.Row + area.Height/2}
						centeredRectangle = centeredRectangle || (shape == crateRectangle && nearTile(bounds.center(), center, 3))
					}
				}
			}
			minimumFormations := 18
			if party.Layout == protocol.DungeonLayoutCastle {
				minimumFormations = 10
				if grandHallFormations < 3 || !centeredRectangle {
					t.Fatalf("seed %d: grand hall has %d formations and centered rectangle %t", seed, grandHallFormations, centeredRectangle)
				}
			}
			minimumFormations -= 2 * len(party.Features)
			if formations < minimumFormations {
				t.Fatalf("seed %d floor %d: got %d formations, want at least %d", seed, level, formations, minimumFormations)
			}
			for shape, count := range shapeCounts {
				if count == 0 {
					t.Fatalf("seed %d floor %d: no formations matching %v", seed, level, cratePatterns[shape])
				}
			}
			blocked := *party
			blocked.Tiles = string(terrain)
			distances := walkDistances(&blocked)
			if len(distances) != strings.Count(blocked.Tiles, ".") {
				t.Fatalf("seed %d floor %d: intact crate walls disconnected parts of the floor", seed, level)
			}
		}
	}
}

func crateFormationBounds(formation []protocol.Tile) room {
	left, top := formation[0].Column, formation[0].Row
	right, bottom := left, top
	for _, tile := range formation[1:] {
		left, right = min(left, tile.Column), max(right, tile.Column)
		top, bottom = min(top, tile.Row), max(bottom, tile.Row)
	}
	return room{left: left, top: top, width: right - left + 1, height: bottom - top + 1}
}

func classifyCrateFormation(count, width, height int) (crateShape, bool) {
	short, long := min(width, height), max(width, height)
	switch {
	case count == 5 && short == 1 && long == 5:
		return crateLine, true
	case count == 5 && short == 3 && long == 3:
		return crateCorner, true
	case count == 8 && short == 2 && long == 4:
		return crateRectangle, true
	default:
		return 0, false
	}
}
