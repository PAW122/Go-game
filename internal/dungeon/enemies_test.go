package dungeon

import (
	"fmt"
	"testing"

	"game/internal/protocol"
)

func TestSpecialistEnemiesAppearInBothDungeonLayouts(t *testing.T) {
	for seed := int64(0); seed < 10; seed++ {
		for _, level := range []int{1, 2} {
			floor := Generate(seed, level)
			counts := make(map[string]int)
			ordinaryEnemies := 0
			for _, enemy := range floor.Enemies {
				if enemy.Kind == protocol.EnemyMimic {
					continue
				}
				counts[enemy.Kind]++
				ordinaryEnemies++
			}
			for kind, every := range map[string]int{
				protocol.EnemyArcher: 6, protocol.EnemyShotgunner: 10, protocol.EnemySniper: 12,
				protocol.EnemyGunner: 12, protocol.EnemyHealer: 30, protocol.EnemyMeteorMage: 30,
			} {
				if got := counts[kind]; got == 0 || got != ordinaryEnemies/every {
					t.Fatalf("seed %d level %d produced %d enemies of kind %s out of %d", seed, level, got, kind, ordinaryEnemies)
				}
			}
			if counts[protocol.EnemySlime]+counts[protocol.EnemySkeleton] < ordinaryEnemies/2 {
				t.Fatalf("seed %d level %d produced too few melee enemies: %v", seed, level, counts)
			}
			if !floor.Valid() {
				t.Fatalf("seed %d level %d produced an invalid roster", seed, level)
			}
		}
	}
}

func TestGeneratedEnemySpawnsScaleWithPartySize(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		for _, level := range []int{1, 2} {
			t.Run(fmt.Sprintf("seed_%d_level_%d", seed, level), func(t *testing.T) {
				solo := GenerateForParty(seed, level, 1)
				pair := GenerateForParty(seed, level, 2)
				party := GenerateForParty(seed, level, 10)
				if solo.Tiles != party.Tiles || solo.Spawn != party.Spawn || solo.Exit != party.Exit {
					t.Fatal("party size changed the floor layout")
				}
				if len(solo.Enemies) < 30 || len(pair.Enemies) <= len(solo.Enemies) || len(party.Enemies) < 96 {
					t.Errorf("spawn counts for solo, pair and party = %d, %d, %d", len(solo.Enemies), len(pair.Enemies), len(party.Enemies))
				}
				if !party.Valid() {
					t.Fatal("party floor is invalid")
				}
				assertEnemySpawnClearance(t, party)
			})
		}
	}
}

func TestGeneratedEnemySpawnsScaleWithDepthAndRespectLimit(t *testing.T) {
	first := GenerateForParty(42, 1, 1)
	deep := GenerateForParty(42, 9, 1)
	if len(deep.Enemies) <= len(first.Enemies) {
		t.Errorf("deeper solo floor has %d enemies, compared with %d on the first floor", len(deep.Enemies), len(first.Enemies))
	}
	largeParty := GenerateForParty(42, 9, 1000)
	if len(largeParty.Enemies) != protocol.MaxDungeonEnemies || !largeParty.Valid() {
		t.Errorf("large party has %d spawns, expected a valid floor capped at %d enemies", len(largeParty.Enemies), protocol.MaxDungeonEnemies)
	}
}

func TestCastlePopulatesHallAndSideRooms(t *testing.T) {
	for seed := int64(0); seed < 40; seed++ {
		for _, level := range []int{2, 8} {
			for _, partySize := range []int{1, 2, 10} {
				floor := GenerateForParty(seed, level, partySize)
				counts := make([]int, len(floor.Rooms))
				for _, enemy := range floor.Enemies {
					if enemy.Kind == protocol.EnemyMimic {
						continue
					}
					for index, room := range floor.Rooms {
						if room.Contains(enemy.Tile) {
							counts[index]++
							break
						}
					}
				}
				if len(counts) == 0 || counts[0] < 8 {
					t.Fatalf("seed %d level %d party %d: hall lacks a full encounter, room counts %v", seed, level, partySize, counts)
				}
				for index, room := range floor.Rooms {
					if room.Contains(floor.Spawn) || room.Contains(floor.Exit) || roomHasFeature(floor, index) {
						if counts[index] != 0 {
							t.Fatalf("seed %d level %d party %d: reserved room %d has %d ordinary enemies", seed, level, partySize, index, counts[index])
						}
						continue
					}
					if counts[index] < 3 || (partySize == 1 && index != 0 && counts[index] >= counts[0]) {
						t.Fatalf("seed %d level %d party %d: unbalanced castle room %d, room counts %v", seed, level, partySize, index, counts)
					}
				}
			}
		}
	}
}

func assertEnemySpawnClearance(t *testing.T, floor *protocol.DungeonFloor) {
	t.Helper()
	for index, enemy := range floor.Enemies {
		for row := enemy.Tile.Row - 2; row <= enemy.Tile.Row+2; row++ {
			for column := enemy.Tile.Column - 2; column <= enemy.Tile.Column+2; column++ {
				if !floor.Walkable(protocol.Tile{Column: column, Row: row}) {
					t.Fatalf("enemy at %+v is too close to a wall", enemy.Tile)
				}
			}
		}
		for _, tile := range [...]protocol.Tile{floor.Spawn, floor.Exit} {
			if dx, dy := enemy.Tile.Column-tile.Column, enemy.Tile.Row-tile.Row; dx >= -5 && dx <= 5 && dy >= -5 && dy <= 5 {
				t.Fatalf("enemy at %+v is too close to entrance or exit %+v", enemy.Tile, tile)
			}
		}
		for _, other := range floor.Enemies[:index] {
			if dx, dy := enemy.Tile.Column-other.Tile.Column, enemy.Tile.Row-other.Tile.Row; dx > -3 && dx < 3 && dy > -3 && dy < 3 {
				t.Fatalf("enemy spawns %+v and %+v are too close", enemy.Tile, other.Tile)
			}
		}
	}
}
