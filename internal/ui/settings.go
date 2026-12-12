package ui

import (
	"fmt"
	"math"

	"game/internal/controls"
	"game/internal/types"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (menu *PauseMenu) drawBindings(page rl.Rectangle, bindings *controls.Bindings, buttons *types.ButtonList) {
	const firstRow = 86
	const rowHeight = 48
	rowsEnd := float32(firstRow + len(controls.Actions)*rowHeight)
	drawPauseHeading("Key bindings", page)
	for index, action := range controls.Actions {
		top := page.Y + float32(firstRow+index*rowHeight)
		rl.DrawText(action.Label(), int32(page.X), int32(top+10), 20, pauseInk)
		key := controls.KeyName(bindings.Key(action))
		capturing := menu.capturing && menu.action == action
		if capturing {
			key = "Press key"
		}
		keyRect := rl.NewRectangle(page.X+page.Width-138, top, 138, 38)
		drawPauseButton(keyRect, key, capturing, buttons, func() {
			menu.action = action
			menu.capturing = true
			menu.rejected = false
		})
	}
	if menu.capturing {
		hint := "Esc cancels"
		if menu.rejected {
			hint = "Choose a different key. Esc cancels."
		}
		rl.DrawText(hint, int32(page.X), int32(page.Y+rowsEnd+4), 18, pauseInk)
	}
	back := rl.NewRectangle(page.X, page.Y+rowsEnd+37, 140, 44)
	drawPauseButton(back, "Back", false, buttons, menu.openSettings)
	reset := rl.NewRectangle(page.X+page.Width-190, back.Y, 190, back.Height)
	drawPauseButton(reset, "Reset defaults", false, buttons, func() {
		bindings.Reset()
		menu.capturing = false
	})
}

func (menu *PauseMenu) drawAudio(page rl.Rectangle, settings *types.Settings, buttons *types.ButtonList) {
	drawPauseHeading("Audio", page)
	slider := rl.NewRectangle(page.X+8, page.Y+143, page.Width-16, 14)
	if menu.draggingVolume {
		menu.draggingVolume = rl.IsMouseButtonDown(rl.MouseLeftButton)
		if menu.draggingVolume || rl.IsMouseButtonReleased(rl.MouseLeftButton) {
			setMusicVolume(settings, (rl.GetMousePosition().X-slider.X)/slider.Width)
		}
	}

	volume := max(0, min(1, settings.AudioVolume))
	label := fmt.Sprintf("%d%%", int(math.Round(float64(volume*100))))
	rl.DrawText("Music volume", int32(page.X), int32(page.Y+97), 24, pauseInk)
	rl.DrawText(label, int32(page.X+page.Width)-rl.MeasureText(label, 24), int32(page.Y+97), 24, pauseInk)

	rl.DrawRectangleRec(slider, pauseHover)
	rl.DrawRectangleRec(rl.NewRectangle(slider.X, slider.Y, slider.Width*volume, slider.Height), pauseInk)
	rl.DrawRectangleLinesEx(slider, 2, pauseInk)
	handle := rl.NewRectangle(slider.X+slider.Width*volume-6, slider.Y-5, 12, slider.Height+10)
	rl.DrawRectangleRec(handle, pausePaper)
	rl.DrawRectangleLinesEx(handle, 2, pauseInk)
	hit := rl.NewRectangle(slider.X-8, slider.Y-11, slider.Width+16, slider.Height+22)
	*buttons = append(*buttons, types.Button{
		Rect: hit,
		Action: func() {
			menu.draggingVolume = true
			setMusicVolume(settings, (rl.GetMousePosition().X-slider.X)/slider.Width)
		},
	})

	status := ""
	switch {
	case settings.MusicDisabled:
		status = "Music disabled for this run"
	case settings.MusicStream == nil:
		status = "Music unavailable"
	}
	if status != "" {
		rl.DrawText(status, int32(page.X), int32(page.Y+179), 18, pauseInk)
	}
	drawPauseButton(pauseRow(page, 230), "Back", false, buttons, menu.Escape)
}

func setMusicVolume(settings *types.Settings, progress float32) {
	volume := max(0, min(1, progress))
	if settings.AudioVolume == volume {
		return
	}
	settings.AudioVolume = volume
	if settings.MusicStream != nil {
		rl.SetAudioStreamVolume(settings.MusicStream.Stream, volume)
	}
}

func (menu *PauseMenu) drawInterface(page rl.Rectangle, settings *types.Settings, buttons *types.ButtonList) {
	drawPauseHeading("UI", page)
	drawInterfaceToggle(pauseRow(page, 92), "Show FPS", &settings.ShowFPS, buttons)
	drawInterfaceToggle(pauseRow(page, 148), "Show enemy paths", &settings.ShowEnemyPaths, buttons)
	drawInterfaceToggle(pauseRow(page, 204), "Show enemy levels", &settings.ShowEnemyLevels, buttons)
	drawPauseButton(pauseRow(page, 278), "Back", false, buttons, menu.Escape)
}

func drawInterfaceToggle(row rl.Rectangle, label string, enabled *bool, buttons *types.ButtonList) {
	if rl.CheckCollisionPointRec(rl.GetMousePosition(), row) {
		rl.DrawRectangleRec(row, pauseHover)
	}
	box := rl.NewRectangle(row.X+9, row.Y+9, 26, 26)
	rl.DrawRectangleRec(box, pausePaper)
	rl.DrawRectangleLinesEx(box, 2, pauseInk)
	if *enabled {
		rl.DrawLineEx(rl.NewVector2(box.X+5, box.Y+13), rl.NewVector2(box.X+11, box.Y+20), 3, pauseInk)
		rl.DrawLineEx(rl.NewVector2(box.X+11, box.Y+20), rl.NewVector2(box.X+21, box.Y+6), 3, pauseInk)
	}
	rl.DrawText(label, int32(row.X+47), int32(row.Y+11), 22, pauseInk)
	*buttons = append(*buttons, types.Button{
		Rect:   row,
		Action: func() { *enabled = !*enabled },
	})
}
