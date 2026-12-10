package worldmap

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadDefaultMap(t *testing.T) {
	world, err := Load(filepath.Join("..", "..", "maps", "one.map"))
	if err != nil {
		t.Fatal(err)
	}
	if world.Width != 20 || world.Height != 20 || len(world.Layers) != 2 || len(world.Collision) != 400 {
		t.Fatalf("got %dx%d, %d visual layers and %d collision tiles", world.Width, world.Height, len(world.Layers), len(world.Collision))
	}
}

func TestLobbyStationsAreReachableFromSpawn(t *testing.T) {
	world, err := Load(filepath.Join("..", "..", "maps", "lobby.map"))
	if err != nil {
		t.Fatal(err)
	}
	type cell struct{ x, y int }
	spawn := cell{16, 20}
	if !world.Walkable(spawn.x, spawn.y) || world.Walkable(0, 0) {
		t.Fatal("expected a walkable spawn and an impassable ocean")
	}
	reachable := map[cell]bool{spawn: true}
	queue := []cell{spawn}
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		for _, offset := range []cell{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			neighbor := cell{next.x + offset.x, next.y + offset.y}
			if !reachable[neighbor] && world.Walkable(neighbor.x, neighbor.y) {
				reachable[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
	for _, station := range []cell{{16, 5}, {8, 13}, {24, 13}} {
		if world.Walkable(station.x, station.y) || !reachable[cell{station.x, station.y + 1}] {
			t.Errorf("station %v must be solid with a reachable approach to the south", station)
		}
	}
}

func TestParseMapLayers(t *testing.T) {
	world, err := parse("2 2\r\ng01 g02 \r\ng03 g04\r\n00 c01\r\n00 00\r\n# @\r\n@ #\r\n")
	if err != nil {
		t.Fatal(err)
	}
	want := Map{
		Width:     2,
		Height:    2,
		Layers:    [][]string{{"g01", "g02", "g03", "g04"}, {"00", "c01", "00", "00"}},
		Collision: []string{"#", "@", "@", "#"},
	}
	if !reflect.DeepEqual(world, want) {
		t.Fatalf("got %#v, want %#v", world, want)
	}
}

func TestParseRejectsInvalidMaps(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"empty", "", "expected map width and height"},
		{"invalid dimensions", "two 1\ng01 g02\n# @", "positive integers"},
		{"zero height", "2 0\ng01 g02\n# @", "positive integers"},
		{"partial layer", "2 2\ng01 g02\n# @\n@ #", "expected complete layers"},
		{"short visual row", "2 1\ng01\n# @", "line 2 has 1 tiles"},
		{"short collision row", "2 1\ng01 g02\n#", "line 3 has 1 tiles"},
		{"missing collision layer", "2 1\ng01 g02", "invalid collision tile"},
		{"short sprite", "2 1\ng01 g\n# @", "invalid sprite"},
		{"zero sprite", "2 1\ng01 g00\n# @", "invalid sprite"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parse(test.data)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got error %v, want it to contain %q", err, test.want)
			}
		})
	}
}
