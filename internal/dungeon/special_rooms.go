package dungeon

import (
	"math/rand/v2"

	"game/internal/protocol"
)

func placeDungeonFeatures(random *rand.Rand, floor *protocol.DungeonFloor, rooms []room) []protocol.DungeonFeature {
	candidates := make([]int, 0, len(rooms))
	for i, area := range rooms {
		if floor.Layout == protocol.DungeonLayoutCastle && i == 0 {
			continue
		}
		if area.contains(floor.Spawn) || area.contains(floor.Exit) || !openAround(floor, area.center(), 2, nil) {
			continue
		}
		candidates = append(candidates, i)
	}
	random.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	const featureChance = 60
	var features []protocol.DungeonFeature
	for _, kind := range [...]protocol.DungeonFeatureKind{protocol.FeatureShop, protocol.FeatureChest} {
		if len(candidates) == 0 || random.IntN(100) >= featureChance {
			continue
		}
		index := candidates[0]
		candidates = candidates[1:]
		features = append(features, protocol.DungeonFeature{Kind: kind, Tile: rooms[index].center(), Room: index})
	}
	return features
}

func roomHasFeature(floor *protocol.DungeonFloor, roomIndex int) bool {
	for _, feature := range floor.Features {
		if feature.Room == roomIndex {
			return true
		}
	}
	return false
}

func assignEncounterWaves(random *rand.Rand, floor *protocol.DungeonFloor) {
	const waveRoomChance = 60
	if random.IntN(100) >= waveRoomChance {
		return
	}
	byRoom := make([][]int, len(floor.Rooms))
	for index, enemy := range floor.Enemies {
		for i, area := range floor.Rooms {
			if area.Contains(enemy.Tile) {
				byRoom[i] = append(byRoom[i], index)
				break
			}
		}
	}
	waves := 2 + random.IntN(2)
	var candidates []int
	for i, enemies := range byRoom {
		if len(enemies) >= waves*2 {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		return
	}
	roomIndex := candidates[random.IntN(len(candidates))]
	floor.Rooms[roomIndex].Waves = waves
	for i, index := range byRoom[roomIndex] {
		floor.Enemies[index].Wave = i % waves
	}
}
