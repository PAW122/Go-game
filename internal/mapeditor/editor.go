package mapeditor

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/PAW122/Go-game/engine/loop"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 800
	screenHeight = 600
	gridSize     = 16
	menuWidth    = 300
	tileSize     = 16 // Rozmiar pojedynczego kafelka w teksturze
	tilePadding  = 5  // Odstęp między kafelkami w menu
	maxMapWidth  = (screenWidth - menuWidth + gridSize - 1) / gridSize
	maxMapHeight = (screenHeight + gridSize - 1) / gridSize
)

var (
	grassSprite        rl.Texture2D
	tiles              []rl.Rectangle
	selectedTile       = -1
	tileMap            [][]int
	mapWidth           = 10
	mapHeight          = 10
	isSettingsMenuOpen bool
	settingsMessage    string
	settingsButton     = rl.NewRectangle(screenWidth-menuWidth+10, screenHeight-30, 100, 20)
	settingsMenu       = rl.NewRectangle(screenWidth-menuWidth+10, 50, 200, 125)
	widthField         = rl.NewRectangle(settingsMenu.X+80, settingsMenu.Y+10, 50, 20)
	heightField        = rl.NewRectangle(settingsMenu.X+80, settingsMenu.Y+45, 50, 20)
	closeSettings      = rl.NewRectangle(settingsMenu.X+10, settingsMenu.Y+75, 100, 20)
)

func StartMapEditor() {
	rl.InitWindow(screenWidth, screenHeight, "Map Editor")
	defer rl.CloseWindow()

	// Wczytaj teksturę
	grassSprite = rl.LoadTexture("assets/Tilesets/Grass.png")
	defer rl.UnloadTexture(grassSprite)

	// Oblicz prostokąty dla każdego kafelka w teksturze
	tiles = extractTiles(grassSprite)

	// Inicjalizacja mapy kafelków
	resetTileMap()

	loop.Run(loop.DefaultFPS, func(loop.Frame) bool {
		handleInput()
		return true
	}, func(loop.Frame) {
		rl.ClearBackground(rl.RayWhite)

		drawEditor()
		drawMenu()

		if isSettingsMenuOpen {
			drawSettingsMenu()
		}

	})
}

func handleInput() {
	if !rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		return
	}
	mouse := rl.GetMousePosition()
	if rl.CheckCollisionPointRec(mouse, settingsButton) {
		isSettingsMenuOpen = !isSettingsMenuOpen
		settingsMessage = ""
		return
	}
	if isSettingsMenuOpen && rl.CheckCollisionPointRec(mouse, settingsMenu) {
		switch {
		case rl.CheckCollisionPointRec(mouse, widthField):
			pasteDimension(&mapWidth, maxMapWidth)
		case rl.CheckCollisionPointRec(mouse, heightField):
			pasteDimension(&mapHeight, maxMapHeight)
		case rl.CheckCollisionPointRec(mouse, closeSettings):
			isSettingsMenuOpen = false
		}
		return
	}
	if mouse.X >= screenWidth-menuWidth {
		for i := range tiles {
			if rl.CheckCollisionPointRec(mouse, paletteTile(i)) {
				selectedTile = i
				break
			}
		}
		return
	}
	if isSettingsMenuOpen || selectedTile < 0 || mouse.X < 0 || mouse.Y < 0 {
		return
	}
	mapX := int(mouse.X) / gridSize
	mapY := int(mouse.Y) / gridSize
	if mapX < mapWidth && mapY < mapHeight {
		tileMap[mapX][mapY] = selectedTile
	}
}

func pasteDimension(dimension *int, maximum int) {
	value, err := strconv.Atoi(strings.TrimSpace(rl.GetClipboardText()))
	if err != nil || value < 1 || value > maximum {
		settingsMessage = fmt.Sprintf("Clipboard value must be 1-%d", maximum)
		return
	}
	settingsMessage = ""
	if value != *dimension {
		*dimension = value
		resetTileMap()
	}
}

func resetTileMap() {
	tileMap = make([][]int, mapWidth)
	for i := range tileMap {
		tileMap[i] = make([]int, mapHeight)
	}
}

func extractTiles(texture rl.Texture2D) []rl.Rectangle {
	var tiles []rl.Rectangle

	tileWidth := float32(tileSize)
	tileHeight := float32(tileSize)

	tilesAcross := int(texture.Width / int32(tileWidth))
	tilesDown := int(texture.Height / int32(tileHeight))

	for y := 0; y < tilesDown; y++ {
		for x := 0; x < tilesAcross; x++ {
			tiles = append(tiles, rl.Rectangle{
				X:      float32(x) * tileWidth,
				Y:      float32(y) * tileHeight,
				Width:  tileWidth,
				Height: tileHeight,
			})
		}
	}

	return tiles
}

func drawEditor() {
	// Rysowanie siatki w polu edytora
	for x := 0; x < (screenWidth - menuWidth); x += gridSize {
		for y := 0; y < screenHeight; y += gridSize {
			rl.DrawRectangleLines(int32(x), int32(y), gridSize, gridSize, rl.LightGray)

			mapX := x / gridSize
			mapY := y / gridSize

			if mapX < mapWidth && mapY < mapHeight {
				tileIndex := tileMap[mapX][mapY]
				if tileIndex >= 0 && tileIndex < len(tiles) {
					rl.DrawTextureRec(grassSprite, tiles[tileIndex], rl.Vector2{X: float32(x), Y: float32(y)}, rl.White)
				}
			}
		}
	}

	// Rysowanie separatora
	rl.DrawLine(screenWidth-menuWidth, 0, screenWidth-menuWidth, screenHeight, rl.Black)
}

func drawMenu() {
	// Rysowanie menu po prawej stronie
	rl.DrawText("Menu", screenWidth-menuWidth+10, 10, 20, rl.Black)
	rl.DrawRectangle(screenWidth-menuWidth, 0, menuWidth, screenHeight, rl.LightGray)

	for i, tile := range tiles {
		rect := paletteTile(i)
		rl.DrawTextureRec(grassSprite, tile, rl.Vector2{X: rect.X, Y: rect.Y}, rl.White)
		color := rl.Black
		if i == selectedTile {
			color = rl.Red
		}
		rl.DrawRectangleLinesEx(rect, 1, color)
	}

	rl.DrawRectangleRec(settingsButton, rl.Gray)
	rl.DrawText("Settings", int32(settingsButton.X)+5, int32(settingsButton.Y)+2, 16, rl.Black)
}

func paletteTile(index int) rl.Rectangle {
	x := screenWidth - menuWidth + (index%5)*(tileSize+tilePadding)
	y := 20 + (index/5)*(tileSize+tilePadding)
	return rl.NewRectangle(float32(x), float32(y), tileSize, tileSize)
}

func drawSettingsMenu() {
	rl.DrawRectangleRec(settingsMenu, rl.LightGray)
	rl.DrawText("Width", int32(settingsMenu.X)+10, int32(widthField.Y)+2, 16, rl.Black)
	rl.DrawRectangleRec(widthField, rl.White)
	rl.DrawText(strconv.Itoa(mapWidth), int32(widthField.X)+5, int32(widthField.Y)+2, 16, rl.Black)
	rl.DrawText("Height", int32(settingsMenu.X)+10, int32(heightField.Y)+2, 16, rl.Black)
	rl.DrawRectangleRec(heightField, rl.White)
	rl.DrawText(strconv.Itoa(mapHeight), int32(heightField.X)+5, int32(heightField.Y)+2, 16, rl.Black)
	rl.DrawRectangleRec(closeSettings, rl.Gray)
	rl.DrawText("Set", int32(closeSettings.X)+5, int32(closeSettings.Y)+2, 16, rl.Black)

	message := settingsMessage
	if message == "" {
		message = "Click a value to paste"
	}
	rl.DrawText(message, int32(settingsMenu.X)+10, int32(settingsMenu.Y)+105, 12, rl.Black)
}
