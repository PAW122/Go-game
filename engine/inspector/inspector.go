// Package inspector provides an interactive preview of Raylib sprite atlases.
package inspector

import (
	"fmt"
	"math"
	"path/filepath"
	"time"

	"github.com/PAW122/Go-game/engine/sprite"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	inspectorBackground = rl.NewColor(18, 22, 30, 255)
	inspectorPanel      = rl.NewColor(26, 32, 42, 255)
	inspectorBorder     = rl.NewColor(56, 70, 87, 255)
	inspectorInk        = rl.NewColor(235, 241, 247, 255)
	inspectorMuted      = rl.NewColor(159, 177, 194, 255)
	inspectorAccent     = rl.NewColor(129, 226, 205, 255)
	inspectorGold       = rl.NewColor(255, 199, 109, 255)
)

// Inspector previews sprites and animations. Its zero value is closed.
type Inspector struct {
	open           bool
	selected, clip int
	assetScroll    int
	playback       sprite.Playback
	atlasZoom      float32
	atlasPan       rl.Vector2
	draggingAtlas  bool
}

// Open shows the inspector without changing its selected sprite or frame.
func (inspector *Inspector) Open() {
	inspector.open = true
}

// Close hides the inspector and stops preview playback.
func (inspector *Inspector) Close() {
	inspector.open = false
	inspector.playback.Pause()
	inspector.draggingAtlas = false
}

// IsOpen reports whether the inspector is visible.
func (inspector *Inspector) IsOpen() bool {
	return inspector.open
}

// Draw handles inspector controls and renders inside the caller's Raylib frame.
// closeHint optionally names the host application's shortcut for closing the inspector.
func (inspector *Inspector) Draw(sprites []sprite.Sprite, now time.Time, closeHint string) {
	if !inspector.open {
		return
	}
	width, height := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	rl.DrawRectangleRec(rl.NewRectangle(0, 0, width, height), inspectorBackground)
	rl.DrawText("Asset inspector", 24, 20, 34, inspectorInk)
	if inspectorButton(rl.NewRectangle(width-153, 19, 129, 36), "Close", true, false) {
		inspector.Close()
		return
	}
	const margin, gap, top, footer = 24, 12, 72, 48
	leftWidth := min(270, max(168, width*.18))
	rightWidth := min(355, max(248, width*.25))
	panelHeight := height - top - footer
	left := rl.NewRectangle(margin, top, leftWidth, panelHeight)
	right := rl.NewRectangle(width-margin-rightWidth, top, rightWidth, panelHeight)
	center := rl.NewRectangle(left.X+left.Width+gap, top, right.X-left.X-left.Width-2*gap, panelHeight)
	if center.Width < 235 || panelHeight < 380 {
		rl.DrawText("Enlarge the window to inspect assets.", margin, top+15, 20, inspectorMuted)
		return
	}
	controls := "Up/Down  Asset     [ / ]  Clip     Left/Right  Frame     Space  Play/Pause"
	if closeHint != "" {
		controls += "     " + closeHint
	}
	drawInspectorText(controls, margin, height-31, width-2*margin, 17, inspectorMuted)
	inspector.drawAssetList(left, sprites)
	if len(sprites) == 0 {
		inspector.playback.Pause()
		inspectorPanelBox(center)
		rl.DrawText("No sprites loaded", int32(center.X+15), int32(center.Y+15), 22, inspectorMuted)
		return
	}
	asset := sprites[inspector.selected]
	frame := inspector.drawPreview(right, asset, now)
	inspector.drawAtlas(center, asset.Atlas, frame.Source)
}

func (inspector *Inspector) drawAssetList(panel rl.Rectangle, sprites []sprite.Sprite) {
	inspectorPanelBox(panel)
	rl.DrawText("Assets", int32(panel.X+14), int32(panel.Y+13), 23, inspectorInk)
	if len(sprites) == 0 {
		return
	}
	count := fmt.Sprint(len(sprites))
	rl.DrawText(count, int32(panel.X+panel.Width)-rl.MeasureText(count, 16)-15, int32(panel.Y+17), 16, inspectorMuted)
	const rowHeight = 42
	list := rl.NewRectangle(panel.X+9, panel.Y+49, panel.Width-23, panel.Height-59)
	visible := max(1, int(list.Height)/rowHeight)
	maxScroll := max(0, len(sprites)-visible)
	inspector.selected = min(inspector.selected, len(sprites)-1)
	mouse := rl.GetMousePosition()
	if rl.CheckCollisionPointRec(mouse, list) {
		inspector.assetScroll -= int(math.Round(float64(rl.GetMouseWheelMove()) * 3))
	}
	inspector.assetScroll = min(max(inspector.assetScroll, 0), maxScroll)
	next := inspector.selected
	if inspectorKey(rl.KeyUp) {
		next = max(0, next-1)
	} else if inspectorKey(rl.KeyDown) {
		next = min(len(sprites)-1, next+1)
	}
	if next != inspector.selected {
		inspector.selectAsset(next)
		inspector.assetScroll = min(max(inspector.assetScroll, next-visible+1), next)
	}
	if maxScroll > 0 {
		track := rl.NewRectangle(list.X+list.Width+4, list.Y, 4, list.Height)
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(mouse, track) {
			inspector.assetScroll = min(maxScroll, int((mouse.Y-track.Y)/track.Height*float32(maxScroll+1)))
		}
		rl.DrawRectangleRec(track, inspectorBackground)
		thumb := max(20, track.Height*float32(visible)/float32(len(sprites)))
		y := track.Y + (track.Height-thumb)*float32(inspector.assetScroll)/float32(maxScroll)
		rl.DrawRectangleRec(rl.NewRectangle(track.X, y, track.Width, thumb), inspectorBorder)
	}
	for index := inspector.assetScroll; index < min(len(sprites), inspector.assetScroll+visible); index++ {
		row := rl.NewRectangle(list.X, list.Y+float32(index-inspector.assetScroll)*rowHeight, list.Width, rowHeight-3)
		hover := rl.CheckCollisionPointRec(mouse, row)
		if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			inspector.selectAsset(index)
		}
		if index == inspector.selected {
			rl.DrawRectangleRec(row, rl.NewColor(39, 67, 69, 255))
			rl.DrawRectangleRec(rl.NewRectangle(row.X, row.Y, 3, row.Height), inspectorAccent)
		} else if hover {
			rl.DrawRectangleRec(row, rl.NewColor(37, 46, 60, 255))
		}
		asset := sprites[index]
		nameY := row.Y + 10
		if asset.Atlas.Path != "" {
			nameY = row.Y + 3
			drawInspectorText(filepath.Base(asset.Atlas.Path), row.X+11, row.Y+23, row.Width-17, 13, inspectorMuted)
		}
		drawInspectorText(asset.Name, row.X+11, nameY, row.Width-17, 18, inspectorInk)
	}
}

func (inspector *Inspector) selectAsset(index int) {
	if index == inspector.selected {
		return
	}
	inspector.selected, inspector.clip = index, 0
	inspector.playback.Reset()
	inspector.atlasZoom, inspector.atlasPan = 1, rl.Vector2{}
}

func (inspector *Inspector) drawPreview(panel rl.Rectangle, asset sprite.Sprite, now time.Time) sprite.Frame {
	inspectorPanelBox(panel)
	x, y, width := panel.X+14, panel.Y+13, panel.Width-28
	rl.DrawText("Preview", int32(x), int32(y), 23, inspectorInk)
	drawInspectorText(asset.Name, x, y+30, width, 16, inspectorMuted)
	if len(asset.Clips) == 0 {
		inspector.playback.Pause()
		rl.DrawText("No clips defined", int32(x), int32(y+73), 18, inspectorMuted)
		return sprite.Frame{}
	}
	preview := rl.NewRectangle(x, y+53, width, min(320, max(72, panel.Height-352)))
	clipRow := preview.Y + preview.Height + 14
	playbackRow := clipRow + 45
	const buttonWidth, buttonHeight = 38, 34
	inspector.clip = min(inspector.clip, len(asset.Clips)-1)
	canChangeClip := len(asset.Clips) > 1
	previousClip := inspectorButton(rl.NewRectangle(x, clipRow, buttonWidth, buttonHeight), "<", canChangeClip, false)
	nextClip := inspectorButton(rl.NewRectangle(x+width-buttonWidth, clipRow, buttonWidth, buttonHeight), ">", canChangeClip, false)
	if canChangeClip && (previousClip || nextClip || inspectorKey(rl.KeyLeftBracket) || inspectorKey(rl.KeyRightBracket)) {
		step := 1
		if previousClip || inspectorKey(rl.KeyLeftBracket) {
			step = -1
		}
		inspector.clip = (inspector.clip + step + len(asset.Clips)) % len(asset.Clips)
		inspector.playback.Reset()
	}
	clip := asset.Clips[inspector.clip]
	label := fmt.Sprintf("%s  %d/%d", clip.Name, inspector.clip+1, len(asset.Clips))
	drawInspectorText(label, x+buttonWidth+8, clipRow+9, width-2*buttonWidth-16, 16, inspectorInk)
	inspector.playback.Advance(clip, now)
	if len(clip.Frames) == 0 {
		rl.DrawText("No frames defined", int32(x), int32(preview.Y+14), 18, inspectorMuted)
		return sprite.Frame{}
	}
	canStep := len(clip.Frames) > 1
	canAnimate := canStep && clip.FrameMillis > 0
	playButtonWidth := min(float32(100), width/3)
	frameButtonWidth := (width - playButtonWidth - 16) / 2
	previousFrame := inspectorButton(rl.NewRectangle(x, playbackRow, frameButtonWidth, buttonHeight), "< Frame", canStep, false)
	play := "Play"
	playing := inspector.playback.IsPlaying()
	if playing {
		play = "Pause"
	}
	if inspectorButton(rl.NewRectangle(x+frameButtonWidth+8, playbackRow, playButtonWidth, buttonHeight), play, canAnimate, playing) ||
		(canAnimate && rl.IsKeyPressed(rl.KeySpace)) {
		if playing {
			inspector.playback.Pause()
		} else {
			inspector.playback.Play(clip, now)
		}
	}
	nextFrame := inspectorButton(rl.NewRectangle(x+frameButtonWidth+playButtonWidth+16, playbackRow, frameButtonWidth, buttonHeight), "Frame >", canStep, false)
	if canStep && (previousFrame || nextFrame || inspectorKey(rl.KeyLeft) || inspectorKey(rl.KeyRight)) {
		step := 1
		if previousFrame || inspectorKey(rl.KeyLeft) {
			step = -1
		}
		inspector.playback.Step(clip, step)
	}
	index, _ := inspector.playback.FrameIndex(clip)
	frame := clip.Frames[index]
	drawInspectorSprite(preview, asset.Atlas.Texture, frame)
	drawInspectorFrameInfo(rl.NewRectangle(x, playbackRow+51, width, panel.Y+panel.Height-playbackRow-57), clip, frame, index)
	return frame
}

func drawInspectorFrameInfo(area rl.Rectangle, clip sprite.Clip, frame sprite.Frame, index int) {
	x, y := area.X, area.Y
	grip := "Not defined"
	if frame.HasGrip {
		grip = fmt.Sprintf("%.1f, %.1f", frame.Grip.X, frame.Grip.Y)
	}
	info := []struct {
		label, value string
		ink          rl.Color
	}{
		{"Frame", fmt.Sprintf("%d / %d", index+1, len(clip.Frames)), inspectorInk},
		{"Source X / Y", fmt.Sprintf("%.0f, %.0f", frame.Source.X, frame.Source.Y), inspectorInk},
		{"Source W / H", fmt.Sprintf("%.0f x %.0f", frame.Source.Width, frame.Source.Height), inspectorInk},
		{"Pivot", fmt.Sprintf("%.1f, %.1f", frame.Pivot.X, frame.Pivot.Y), inspectorAccent},
		{"Grip", grip, inspectorGold},
	}
	if len(clip.Frames) > 1 && clip.FrameMillis > 0 {
		info[0].value += fmt.Sprintf("  |  %d ms", clip.FrameMillis)
	}
	rowHeight := min(float32(27), area.Height/float32(len(info)))
	rl.BeginScissorMode(int32(area.X), int32(area.Y), int32(area.Width), int32(area.Height))
	for index, row := range info {
		top := y + float32(index)*rowHeight
		rl.DrawRectangleRec(rl.NewRectangle(x, top, area.Width, 1), inspectorBorder)
		rl.DrawText(row.label, int32(x+2), int32(top+6), 15, inspectorMuted)
		drawInspectorText(row.value, x+area.Width*.45, top+6, area.Width*.55-4, 15, row.ink)
	}
	rl.EndScissorMode()
}

func (inspector *Inspector) drawAtlas(panel rl.Rectangle, atlas sprite.Atlas, source rl.Rectangle) {
	inspectorPanelBox(panel)
	x, y := panel.X+14, panel.Y+13
	drawInspectorText(atlas.Name, x, y, panel.Width-219, 23, inspectorInk)
	details := fmt.Sprintf("%d x %d px", atlas.Texture.Width, atlas.Texture.Height)
	if atlas.Path != "" {
		details = atlas.Path + "  |  " + details
	}
	drawInspectorText(details, x, y+30, panel.Width-28, 16, inspectorMuted)
	view := rl.NewRectangle(x, y+55, panel.Width-28, panel.Height-86)
	if atlas.Texture.ID == 0 || atlas.Texture.Width <= 0 || atlas.Texture.Height <= 0 {
		rl.DrawText("Texture unavailable", int32(x), int32(view.Y+13), 18, inspectorMuted)
		return
	}
	fit := min(view.Width/float32(atlas.Texture.Width), view.Height/float32(atlas.Texture.Height))
	center := rl.NewVector2(view.X+view.Width/2, view.Y+view.Height/2)
	inspector.atlasZoom = max(1, inspector.atlasZoom)
	toolbar := panel.X + panel.Width - 200
	if inspectorButton(rl.NewRectangle(toolbar, y-2, 32, 27), "-", inspector.atlasZoom > 1, false) {
		inspector.zoomAtlas(.8, center, center)
	}
	if inspectorButton(rl.NewRectangle(toolbar+38, y-2, 45, 27), "Fit", true, false) {
		inspector.atlasZoom, inspector.atlasPan = 1, rl.Vector2{}
	}
	if inspectorButton(rl.NewRectangle(toolbar+89, y-2, 32, 27), "+", inspector.atlasZoom < 16, false) {
		inspector.zoomAtlas(1.25, center, center)
	}
	if inspectorButton(rl.NewRectangle(toolbar+127, y-2, 59, 27), "Focus", source.Width > 0 && source.Height > 0, false) {
		focus := .66 * min(view.Width/source.Width, view.Height/source.Height)
		inspector.atlasZoom = min(16, max(1, focus/fit))
		scale := fit * inspector.atlasZoom
		inspector.atlasPan = rl.NewVector2(
			(float32(atlas.Texture.Width)/2-source.X-source.Width/2)*scale,
			(float32(atlas.Texture.Height)/2-source.Y-source.Height/2)*scale,
		)
	}
	mouse := rl.GetMousePosition()
	if rl.CheckCollisionPointRec(mouse, view) {
		if wheel := rl.GetMouseWheelMove(); wheel != 0 {
			inspector.zoomAtlas(float32(math.Pow(1.22, float64(wheel))), mouse, center)
		}
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			inspector.draggingAtlas = true
		}
	}
	if !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		inspector.draggingAtlas = false
	}
	if inspector.draggingAtlas {
		inspector.atlasPan = rl.Vector2Add(inspector.atlasPan, rl.GetMouseDelta())
	}
	scale := fit * inspector.atlasZoom
	textureWidth, textureHeight := float32(atlas.Texture.Width)*scale, float32(atlas.Texture.Height)*scale
	limitX, limitY := max(0, (textureWidth-view.Width)/2), max(0, (textureHeight-view.Height)/2)
	inspector.atlasPan.X = min(max(inspector.atlasPan.X, -limitX), limitX)
	inspector.atlasPan.Y = min(max(inspector.atlasPan.Y, -limitY), limitY)
	destination := rl.NewRectangle(center.X+inspector.atlasPan.X-textureWidth/2, center.Y+inspector.atlasPan.Y-textureHeight/2, textureWidth, textureHeight)
	rl.BeginScissorMode(int32(view.X), int32(view.Y), int32(view.Width), int32(view.Height))
	drawInspectorCheckerboard(view, 26)
	rl.DrawTexturePro(atlas.Texture, rl.NewRectangle(0, 0, float32(atlas.Texture.Width), float32(atlas.Texture.Height)),
		destination, rl.Vector2{}, 0, rl.White)
	if source.Width > 0 && source.Height > 0 {
		frame := rl.NewRectangle(destination.X+source.X*scale, destination.Y+source.Y*scale,
			max(3, source.Width*scale), max(3, source.Height*scale))
		rl.DrawRectangleLinesEx(frame, 2, inspectorGold)
	}
	rl.EndScissorMode()
	text := fmt.Sprintf("%.0f%%  |  Wheel zoom  |  Drag to pan", scale*100)
	drawInspectorText(text, x, view.Y+view.Height+5, panel.Width-28, 14, inspectorMuted)
}

func (inspector *Inspector) zoomAtlas(factor float32, focus, center rl.Vector2) {
	zoom := min(16, max(1, inspector.atlasZoom*factor))
	ratio := zoom / inspector.atlasZoom
	inspector.atlasPan = rl.Vector2Add(rl.Vector2Scale(inspector.atlasPan, ratio), rl.Vector2Scale(rl.Vector2Subtract(focus, center), 1-ratio))
	inspector.atlasZoom = zoom
}

func drawInspectorSprite(panel rl.Rectangle, texture rl.Texture2D, frame sprite.Frame) {
	rl.BeginScissorMode(int32(panel.X), int32(panel.Y), int32(panel.Width), int32(panel.Height))
	drawInspectorCheckerboard(panel, 18)
	if texture.ID != 0 && frame.Source.Width > 0 && frame.Source.Height > 0 {
		scale := min((panel.Width-34)/frame.Source.Width, (panel.Height-34)/frame.Source.Height)
		if scale >= 1 {
			scale = float32(math.Floor(float64(min(scale, 12))))
		}
		width, height := frame.Source.Width*scale, frame.Source.Height*scale
		crop := rl.NewRectangle(panel.X+(panel.Width-width)/2, panel.Y+(panel.Height-height)/2, width, height)
		rl.DrawTexturePro(texture, frame.Source, crop, rl.Vector2{}, 0, rl.White)
		rl.DrawRectangleLinesEx(crop, 1, inspectorBorder)
		pivot := rl.NewVector2(crop.X+frame.Pivot.X*scale, crop.Y+frame.Pivot.Y*scale)
		rl.DrawLineEx(rl.NewVector2(pivot.X-6, pivot.Y), rl.NewVector2(pivot.X+6, pivot.Y), 2, inspectorAccent)
		rl.DrawLineEx(rl.NewVector2(pivot.X, pivot.Y-6), rl.NewVector2(pivot.X, pivot.Y+6), 2, inspectorAccent)
		if frame.HasGrip {
			grip := rl.NewVector2(crop.X+frame.Grip.X*scale, crop.Y+frame.Grip.Y*scale)
			rl.DrawCircleLines(int32(grip.X), int32(grip.Y), 6, inspectorGold)
			rl.DrawCircleV(grip, 2, inspectorGold)
		}
	}
	rl.EndScissorMode()
}

func drawInspectorCheckerboard(area rl.Rectangle, size int32) {
	base, alternate := rl.NewColor(19, 24, 34, 255), rl.NewColor(26, 33, 45, 255)
	rl.DrawRectangleRec(area, base)
	columns, rows := int32(area.Width)/size+1, int32(area.Height)/size+1
	for row := int32(0); row < rows; row++ {
		for column := row % 2; column < columns; column += 2 {
			rl.DrawRectangle(int32(area.X)+column*size, int32(area.Y)+row*size, size, size, alternate)
		}
	}
}

func inspectorPanelBox(rect rl.Rectangle) {
	rl.DrawRectangleRec(rect, inspectorPanel)
	rl.DrawRectangleLinesEx(rect, 1, inspectorBorder)
}

func inspectorButton(rect rl.Rectangle, label string, enabled, active bool) bool {
	fill, ink, border := inspectorPanel, inspectorInk, inspectorBorder
	hover := enabled && rl.CheckCollisionPointRec(rl.GetMousePosition(), rect)
	if !enabled {
		ink = rl.NewColor(105, 121, 142, 255)
	} else if hover || active {
		fill, border = rl.NewColor(38, 64, 69, 255), inspectorAccent
	}
	rl.DrawRectangleRec(rect, fill)
	rl.DrawRectangleLinesEx(rect, 1, border)
	const size = 16
	x := int32(rect.X + (rect.Width-float32(rl.MeasureText(label, size)))/2)
	y := int32(rect.Y + (rect.Height-size)/2)
	rl.DrawText(label, x, y, size, ink)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func inspectorKey(key int32) bool {
	return rl.IsKeyPressed(key) || rl.IsKeyPressedRepeat(key)
}

func drawInspectorText(text string, x, y, width float32, size int32, ink rl.Color) {
	if width < float32(rl.MeasureText("...", size)) {
		return
	}
	if float32(rl.MeasureText(text, size)) > width {
		runes := []rune(text)
		for len(runes) > 0 && float32(rl.MeasureText(string(runes)+"...", size)) > width {
			runes = runes[:len(runes)-1]
		}
		text = string(runes) + "..."
	}
	rl.DrawText(text, int32(x), int32(y), size, ink)
}
