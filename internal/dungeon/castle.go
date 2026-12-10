package dungeon

import (
	"math/rand/v2"

	"game/internal/protocol"
)

func carveCastle(tiles []byte, random *rand.Rand) (rooms, portalRooms []room) {
	const inset = 4
	center := mapSize / 2
	hallWidth := 26 + 2*random.IntN(2)
	hallTop := 28 + random.IntN(4)
	hall := room{left: center - hallWidth/2, top: hallTop, width: hallWidth, height: mapSize - 2*hallTop}

	vaultWidth, vaultHeight := 19+random.IntN(5), 16+random.IntN(3)
	vaultRight, vaultBottom := mapSize-inset-vaultWidth, mapSize-inset-vaultHeight
	northwest := room{left: inset, top: inset, width: vaultWidth, height: vaultHeight}
	northeast := room{left: vaultRight, top: inset, width: vaultWidth, height: vaultHeight}
	southwest := room{left: inset, top: vaultBottom, width: vaultWidth, height: vaultHeight}
	southeast := room{left: vaultRight, top: vaultBottom, width: vaultWidth, height: vaultHeight}

	// The side chambers occupy the wings between the corner vaults and the transverse gallery.
	chamberHeight := 16 + random.IntN(3)
	upperChamberBottom := center - 7
	upperChamberTop, lowerChamberTop := upperChamberBottom-chamberHeight, mapSize-upperChamberBottom
	upperWest := room{left: inset, top: upperChamberTop, width: vaultWidth, height: chamberHeight}
	upperEast := room{left: vaultRight, top: upperChamberTop, width: vaultWidth, height: chamberHeight}
	lowerWest := room{left: inset, top: lowerChamberTop, width: vaultWidth, height: chamberHeight}
	lowerEast := room{left: vaultRight, top: lowerChamberTop, width: vaultWidth, height: chamberHeight}

	vestibuleWidth, vestibuleHeight := 21+2*random.IntN(4), 15+random.IntN(4)
	vestibuleLeft := center - vestibuleWidth/2
	north := room{left: vestibuleLeft, top: inset, width: vestibuleWidth, height: vestibuleHeight}
	south := room{left: vestibuleLeft, top: mapSize - inset - vestibuleHeight, width: vestibuleWidth, height: vestibuleHeight}

	rooms = []room{hall, north, south, northwest, northeast, southwest, southeast, upperWest, upperEast, lowerWest, lowerEast}
	for _, area := range rooms {
		paintArea(tiles, area, '.')
	}

	// The perimeter galleries run through the wings and the central cross joins them to the hall.
	galleryHalf := 3 + random.IntN(2)
	carveBetween(tiles, northwest.center(), northeast.center(), galleryHalf)
	carveBetween(tiles, southwest.center(), southeast.center(), galleryHalf)
	carveBetween(tiles, northwest.center(), southwest.center(), galleryHalf)
	carveBetween(tiles, northeast.center(), southeast.center(), galleryHalf)
	carveBetween(tiles, north.center(), south.center(), galleryHalf+1)
	carveBetween(tiles, protocol.Tile{Column: northwest.center().Column, Row: center},
		protocol.Tile{Column: northeast.center().Column, Row: center}, 4+random.IntN(2))

	// Two lines of stone pillars leave clear aisles through the grand hall.
	pillarInset := 5 + random.IntN(2)
	first, second := hall.top+4, hall.top+10+random.IntN(2)
	for _, row := range [...]int{first, second, mapSize - second - 2, mapSize - first - 2} {
		for _, column := range [...]int{hall.left + pillarInset, hall.left + hall.width - pillarInset - 2} {
			paintArea(tiles, room{left: column, top: row, width: 2, height: 2}, '#')
		}
	}

	if random.IntN(2) == 0 {
		transposeCastle(tiles, rooms)
	}
	// Enemy allocation expects the hall first, and portals use only the side rooms.
	return rooms, rooms[1:]
}

func transposeCastle(tiles []byte, rooms []room) {
	for row := range mapSize {
		for column := row + 1; column < mapSize; column++ {
			a, b := row*mapSize+column, column*mapSize+row
			tiles[a], tiles[b] = tiles[b], tiles[a]
		}
	}
	for i, area := range rooms {
		rooms[i] = room{left: area.top, top: area.left, width: area.height, height: area.width}
	}
}
