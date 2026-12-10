package dungeon

import (
	"slices"
	"testing"

	"game/internal/protocol"
)

func TestDungeonGeneratesOptionalShopsChestsAndWaveRooms(t *testing.T) {
	for _, level := range []int{1, 2} {
		shopCount, chestCount := 0, 0
		var waveCounts [4]int
		for seed := range int64(60) {
			floor := Generate(seed, level)
			party := GenerateForParty(seed, level, 10)
			if !floor.Valid() || !party.Valid() || !slices.Equal(floor.Features, party.Features) {
				t.Fatalf("seed %d level %d: invalid or party-dependent features", seed, level)
			}
			for _, feature := range floor.Features {
				area := floor.Rooms[feature.Room]
				if area.Contains(floor.Spawn) || area.Contains(floor.Exit) || area.Waves != 0 ||
					(level == 2 && feature.Room == 0) || !openAround(floor, feature.Tile, 2, nil) {
					t.Fatalf("seed %d: unsafe placement for %+v", seed, feature)
				}
				if roomHasEnemies(area, floor.Enemies) {
					t.Fatalf("seed %d: feature occupied by ordinary enemies: %+v", seed, feature)
				}
				for _, crate := range floor.Crates {
					if area.Contains(crate) {
						t.Fatalf("seed %d: feature room contains crate at %+v", seed, crate)
					}
				}
				mimics := 0
				for _, enemy := range floor.Enemies {
					if enemy.Kind == protocol.EnemyMimic && enemy.Tile == feature.Tile {
						mimics++
					}
				}
				switch feature.Kind {
				case protocol.FeatureShop:
					shopCount++
					if mimics != 0 {
						t.Fatalf("seed %d: shop has a mimic slot", seed)
					}
				case protocol.FeatureChest:
					chestCount++
					if mimics != 1 {
						t.Fatalf("seed %d: chest has %d mimic slots", seed, mimics)
					}
				}
			}
			for roomIndex, area := range floor.Rooms {
				if area.Waves == 0 {
					continue
				}
				waveCounts[area.Waves]++
				var enemiesPerWave [3]int
				for _, enemy := range floor.Enemies {
					if area.Contains(enemy.Tile) {
						enemiesPerWave[enemy.Wave]++
					}
				}
				for wave, count := range enemiesPerWave[:area.Waves] {
					if count < 2 {
						t.Fatalf("seed %d: room %d wave %d has %d enemies", seed, roomIndex, wave, count)
					}
				}
				if !slices.ContainsFunc(floor.Doors, func(door protocol.DungeonDoor) bool { return door.Room == roomIndex }) {
					t.Fatalf("seed %d: wave room %d has no gates", seed, roomIndex)
				}
			}
		}
		if shopCount == 0 || shopCount >= 60 || chestCount == 0 || chestCount >= 60 || waveCounts[2] == 0 || waveCounts[3] == 0 {
			t.Fatalf("level %d: missing optional layouts (shops %d, chests %d, waves %v)", level, shopCount, chestCount, waveCounts)
		}
	}
}
