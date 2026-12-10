package worldmap

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Map struct {
	Width     int
	Height    int
	Layers    [][]string
	Collision []string
}

func (world Map) Walkable(column, row int) bool {
	return column >= 0 && row >= 0 && column < world.Width && row < world.Height &&
		world.Collision[row*world.Width+column] == "@"
}

// Load reads visual layers followed by a collision layer. Each layer has Height rows.
func Load(path string) (Map, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Map{}, err
	}
	world, err := parse(string(data))
	if err != nil {
		return Map{}, fmt.Errorf("load map %q: %w", path, err)
	}
	return world, nil
}

func parse(data string) (Map, error) {
	lines := strings.Split(strings.TrimSpace(data), "\n")
	header := strings.Fields(lines[0])
	if len(header) != 2 {
		return Map{}, fmt.Errorf("expected map width and height on line 1")
	}
	width, widthErr := strconv.Atoi(header[0])
	height, heightErr := strconv.Atoi(header[1])
	if widthErr != nil || heightErr != nil || width < 1 || height < 1 {
		return Map{}, fmt.Errorf("map width and height must be positive integers")
	}

	rows := lines[1:]
	if len(rows) < height || len(rows)%height != 0 {
		return Map{}, fmt.Errorf("expected complete layers of %d rows, found %d rows", height, len(rows))
	}

	world := Map{Width: width, Height: height}
	visualRows := len(rows) - height
	var tiles []string
	for i, row := range rows {
		fields := strings.Fields(row)
		if len(fields) != width {
			return Map{}, fmt.Errorf("line %d has %d tiles, expected %d", i+2, len(fields), width)
		}
		for column, tile := range fields {
			if i < visualRows && !validSprite(tile) {
				return Map{}, fmt.Errorf("invalid sprite %q on line %d, column %d", tile, i+2, column+1)
			}
			if i >= visualRows && tile != "#" && tile != "@" {
				return Map{}, fmt.Errorf("invalid collision tile %q on line %d, column %d", tile, i+2, column+1)
			}
		}
		tiles = append(tiles, fields...)
		if (i+1)%height == 0 {
			if i < visualRows {
				world.Layers = append(world.Layers, tiles)
			} else {
				world.Collision = tiles
			}
			tiles = nil
		}
	}
	return world, nil
}

func validSprite(sprite string) bool {
	if sprite == "00" {
		return true
	}
	return len(sprite) == 3 && (sprite[0] == 'g' || sprite[0] == 'c' || sprite[0] == 'l') &&
		sprite[1] >= '0' && sprite[1] <= '9' && sprite[2] >= '0' && sprite[2] <= '9' &&
		sprite[1:] != "00"
}
