package ui

import (
	"game/internal/controls"
	"game/internal/types"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type pausePage uint8

const (
	pauseClosed pausePage = iota
	pauseHome
	pauseSettings
	pauseBindings
	pauseAudio
	pauseInterface
)

var (
	pauseInk    = rl.NewColor(23, 24, 23, 255)
	pausePaper  = rl.NewColor(253, 253, 253, 255)
	pauseHover  = rl.NewColor(232, 232, 232, 255)
	pauseActive = rl.NewColor(44, 44, 44, 255)
	pauseRule   = rl.NewColor(207, 207, 207, 255)
	pauseShade  = rl.NewColor(19, 28, 23, 135)
)

type PauseMenu struct {
	page           pausePage
	capturing      bool
	action         controls.Action
	rejected       bool
	draggingVolume bool
}

func (menu *PauseMenu) Open() {
	*menu = PauseMenu{page: pauseHome}
}

func (menu *PauseMenu) Close() {
	*menu = PauseMenu{}
}

func (menu *PauseMenu) IsOpen() bool {
	return menu.page != pauseClosed
}

func (menu *PauseMenu) Capturing() bool {
	return menu.capturing
}

func (menu *PauseMenu) Escape() {
	switch {
	case menu.capturing:
		menu.capturing = false
		menu.rejected = false
	case menu.page == pauseBindings || menu.page == pauseAudio || menu.page == pauseInterface:
		menu.openSettings()
	case menu.page == pauseSettings:
		menu.page = pauseHome
	default:
		menu.Close()
	}
}

func (menu *PauseMenu) HandleKey(key int32, bindings *controls.Bindings) {
	if !menu.capturing || key == 0 {
		return
	}
	if key == rl.KeyEscape {
		menu.Escape()
		return
	}
	menu.rejected = !bindings.Rebind(menu.action, key)
	menu.capturing = menu.rejected
}

func (menu *PauseMenu) openSettings() {
	menu.page = pauseSettings
	menu.capturing = false
	menu.rejected = false
	menu.draggingVolume = false
}

func (menu *PauseMenu) Draw(texture rl.Texture2D, bindings *controls.Bindings, settings *types.Settings, buttons *types.ButtonList, paused bool, quit, leave func()) {
	if !menu.IsOpen() {
		return
	}
	rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), pauseShade)
	book := drawBook(texture, blankBookOrigin, bookSpreadWidth)
	const margin = 68
	left := rl.NewRectangle(book.X+margin, book.Y+106, book.Width/2-2*margin, book.Height-106)
	right := left
	right.X += book.Width / 2

	heading := "Menu"
	if paused {
		heading = "Paused"
	}
	drawPauseHeading(heading, left)
	drawPauseButton(pauseRow(left, 92), "Continue", menu.page == pauseHome, buttons, menu.Close)
	drawPauseButton(pauseRow(left, 154), "Settings", menu.page != pauseHome, buttons, menu.openSettings)
	drawPauseButton(pauseRow(left, 216), "Exit game", false, buttons, quit)
	if leave != nil {
		drawPauseButton(pauseRow(left, 278), "Return to Lobby", false, buttons, leave)
	}
	rl.DrawText("Esc  Back / resume", int32(left.X), int32(left.Y+340), 18, pauseInk)

	switch menu.page {
	case pauseSettings:
		drawPauseHeading("Settings", right)
		drawPauseButton(pauseRow(right, 92), "Key bindings", false, buttons, func() { menu.page = pauseBindings })
		drawPauseButton(pauseRow(right, 154), "Audio", false, buttons, func() { menu.page = pauseAudio })
		drawPauseButton(pauseRow(right, 216), "UI", false, buttons, func() { menu.page = pauseInterface })
		drawPauseButton(pauseRow(right, 278), "Back", false, buttons, menu.Escape)
	case pauseBindings:
		menu.drawBindings(right, bindings, buttons)
	case pauseAudio:
		menu.drawAudio(right, settings, buttons)
	case pauseInterface:
		menu.drawInterface(right, settings, buttons)
	}
}

func drawPauseHeading(title string, page rl.Rectangle) {
	rl.DrawText(title, int32(page.X), int32(page.Y), 42, pauseInk)
	rl.DrawRectangleRec(rl.NewRectangle(page.X, page.Y+59, page.Width, 2), pauseRule)
}

func pauseRow(page rl.Rectangle, top float32) rl.Rectangle {
	return rl.NewRectangle(page.X, page.Y+top, page.Width, 44)
}

func drawPauseButton(rect rl.Rectangle, label string, active bool, buttons *types.ButtonList, action func()) {
	fill, hover, ink := pausePaper, pauseHover, pauseInk
	if active {
		fill, hover, ink = pauseInk, pauseActive, pausePaper
	}
	if rl.CheckCollisionPointRec(rl.GetMousePosition(), rect) {
		fill = hover
	}
	rl.DrawRectangleRec(rl.NewRectangle(rect.X+2, rect.Y+2, rect.Width, rect.Height), pauseRule)
	rl.DrawRectangleRec(rect, fill)
	rl.DrawRectangleLinesEx(rect, 2, pauseInk)
	const textSize int32 = 22
	x := rect.X + (rect.Width-float32(rl.MeasureText(label, textSize)))/2
	y := rect.Y + (rect.Height-float32(textSize))/2
	rl.DrawText(label, int32(x), int32(y), textSize, ink)
	*buttons = append(*buttons, types.Button{Rect: rect, Action: action})
}
