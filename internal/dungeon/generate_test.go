package dungeon

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"game/internal/protocol"
)

func TestGenerateReproducesLayout(t *testing.T) {
	first := Generate(315, 1)
	if again := Generate(315, 1); !reflect.DeepEqual(again, first) {
		t.Fatal("same seed and level produced different floors")
	}
	if Generate(316, 1).Tiles == first.Tiles {
		t.Error("different seed produced the same layout")
	}
	if Generate(315, 2).Tiles == first.Tiles {
		t.Error("different level produced the same layout")
	}
	if Generate(315, 2).Tiles == Generate(316, 2).Tiles {
		t.Error("different seed produced the same castle layout")
	}
}

func TestGenerateAlternatesLayouts(t *testing.T) {
	for level, want := range []protocol.DungeonLayout{
		protocol.DungeonLayoutClassic, protocol.DungeonLayoutCastle,
		protocol.DungeonLayoutClassic, protocol.DungeonLayoutCastle,
	} {
		floor := Generate(315, level+1)
		if floor.Layout != want {
			t.Errorf("floor %d uses layout %q, want %q", floor.Level, floor.Layout, want)
		}
	}
}

func TestGeneratedFloorsAreConnectedAndEnclosed(t *testing.T) {
	for seed := int64(-20); seed < 80; seed++ {
		for level := 1; level <= 3; level++ {
			t.Run(fmt.Sprintf("seed_%d_level_%d", seed, level), func(t *testing.T) {
				floor := GenerateForParty(seed, level, 10)
				if floor.Seed != seed || floor.Level != level || !floor.Valid() {
					t.Fatal("invalid floor or missing generation metadata")
				}
				if floor.Width != 96 || floor.Height != 96 {
					t.Errorf("floor size is %d×%d, want 96×96", floor.Width, floor.Height)
				}
				for column := 0; column < floor.Width; column++ {
					if floor.Walkable(protocol.Tile{Column: column}) ||
						floor.Walkable(protocol.Tile{Column: column, Row: floor.Height - 1}) {
						t.Fatalf("open outer wall at column %d", column)
					}
				}
				for row := 0; row < floor.Height; row++ {
					if floor.Walkable(protocol.Tile{Row: row}) ||
						floor.Walkable(protocol.Tile{Column: floor.Width - 1, Row: row}) {
						t.Fatalf("open outer wall at row %d", row)
					}
				}
				distances := walkDistances(floor)
				if len(distances) != strings.Count(floor.Tiles, ".") {
					t.Error("some floor tiles are unreachable from the spawn")
				}
				if distance := distances[floor.Exit]; distance < 3*cellSize {
					t.Errorf("exit is only %d steps away", distance)
				}
				for _, portal := range [...]protocol.Tile{floor.Spawn, floor.Exit} {
					if !slices.ContainsFunc(floor.Rooms, func(room protocol.DungeonRoom) bool {
						return room.Contains(portal)
					}) {
						t.Errorf("no room metadata contains portal %+v", portal)
					}
					for row := portal.Row - 4; row <= portal.Row+4; row++ {
						for column := portal.Column - 4; column <= portal.Column+4; column++ {
							if !floor.Walkable(protocol.Tile{Column: column, Row: row}) {
								t.Fatalf("portal %+v has no clear 9×9 gathering area", portal)
							}
						}
					}
				}
			})
		}
	}
}

func TestGeneratedRoomsHaveSpaceForCombat(t *testing.T) {
	const roomSide = 17
	for seed := int64(0); seed < 10; seed++ {
		floor := Generate(seed, 1)
		roomCount := 0
		for row := 0; row < floor.Height; row += cellSize {
			for column := 0; column < floor.Width; column += cellSize {
				if cellHasOpenSquare(floor, column, row, roomSide) {
					roomCount++
				}
			}
		}
		if roomCount < 12 || roomCount > 16 {
			t.Errorf("seed %d: found %d rooms with an open %d×%d square, want 12–16", seed, roomCount, roomSide, roomSide)
		}
		if len(floor.Rooms) != roomCount {
			t.Errorf("seed %d: metadata has %d rooms, map has %d", seed, len(floor.Rooms), roomCount)
		}
	}
}

func TestCastleSideRoomsCanBeReachedAroundHall(t *testing.T) {
	for seed := int64(-20); seed < 80; seed++ {
		floor := Generate(seed, 2)
		if len(floor.Rooms) < 11 {
			t.Fatalf("seed %d: got %d castle rooms, want at least 11", seed, len(floor.Rooms))
		}
		hall := floor.Rooms[0]
		if hall.Width*hall.Height > 1200 {
			t.Fatalf("seed %d: hall occupies %d tiles", seed, hall.Width*hall.Height)
		}
		withoutHall := *floor
		tiles := []byte(floor.Tiles)
		paintArea(tiles, room{left: hall.Column, top: hall.Row, width: hall.Width, height: hall.Height}, '#')
		withoutHall.Tiles = string(tiles)
		distances := walkDistances(&withoutHall)
		if _, ok := distances[floor.Exit]; !ok {
			t.Fatalf("seed %d: castle exit cannot be reached without crossing the hall", seed)
		}
		for i, side := range floor.Rooms[1:] {
			if min(side.Width, side.Height) < 15 {
				t.Fatalf("seed %d: castle room %d is too narrow (%d by %d)", seed, i+1, side.Width, side.Height)
			}
			center := protocol.Tile{Column: side.Column + side.Width/2, Row: side.Row + side.Height/2}
			if _, ok := distances[center]; !ok {
				t.Fatalf("seed %d: castle room %d cannot be reached without crossing the hall", seed, i+1)
			}
		}
	}
}

func TestCastleHasLongGalleriesAndPillars(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		floor := Generate(seed, 2)
		const galleryLength = 70
		gallery := strings.Repeat(".", galleryLength)
		pillars, galleryRows := 0, 0
		for row := range floor.Height {
			tiles := floor.Tiles[row*floor.Width : (row+1)*floor.Width]
			if strings.Contains(tiles, gallery) {
				galleryRows++
			}
			if row+4 > floor.Height {
				continue
			}
			for column := 0; column+4 <= floor.Width; column++ {
				start := row*floor.Width + column
				if floor.Tiles[start:start+4] == "...." &&
					floor.Tiles[start+floor.Width:start+floor.Width+4] == ".##." &&
					floor.Tiles[start+2*floor.Width:start+2*floor.Width+4] == ".##." &&
					floor.Tiles[start+3*floor.Width:start+3*floor.Width+4] == "...." {
					pillars++
					pillar := protocol.Tile{Column: column + 1, Row: row + 1}
					if !slices.ContainsFunc(floor.Rooms, func(room protocol.DungeonRoom) bool {
						return room.Contains(pillar)
					}) {
						t.Errorf("seed %d: no room metadata contains pillar at %+v", seed, pillar)
					}
				}
			}
		}
		if galleryRows < 7 {
			t.Errorf("seed %d: found %d rows with %d open tiles, want at least 7", seed, galleryRows, galleryLength)
		}
		if pillars != 8 {
			t.Errorf("seed %d: found %d freestanding pillars, want 8", seed, pillars)
		}
	}
}

func cellHasOpenSquare(floor *protocol.DungeonFloor, left, top, side int) bool {
	openRow := strings.Repeat(".", side)
	for row := top; row <= top+cellSize-side; row++ {
		for column := left; column <= left+cellSize-side; column++ {
			height := 0
			for height < side {
				start := (row+height)*floor.Width + column
				if floor.Tiles[start:start+side] != openRow {
					break
				}
				height++
			}
			if height == side {
				return true
			}
		}
	}
	return false
}

func walkDistances(floor *protocol.DungeonFloor) map[protocol.Tile]int {
	queue := []protocol.Tile{floor.Spawn}
	distances := map[protocol.Tile]int{floor.Spawn: 0}
	for cursor := 0; cursor < len(queue); cursor++ {
		current := queue[cursor]
		for _, direction := range directions {
			next := protocol.Tile{Column: current.Column + direction.Column, Row: current.Row + direction.Row}
			if _, visited := distances[next]; !visited && floor.Walkable(next) {
				distances[next] = distances[current] + 1
				queue = append(queue, next)
			}
		}
	}
	return distances
}
