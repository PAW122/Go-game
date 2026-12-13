package ui

import (
	"slices"

	"game/internal/types"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type EncyclopediaView struct {
	Enemies, Items []EncyclopediaEntry
}

type EncyclopediaEntry struct {
	ID, Name, Description string
	Stats                 []EncyclopediaStat
	DrawIcon              func(rl.Rectangle)
}

type EncyclopediaStat struct {
	Label, Value string
}

type encyclopediaSection uint8

const (
	encyclopediaEnemies encyclopediaSection = iota
	encyclopediaItems
)

const encyclopediaRows = 6

var (
	encyclopediaInk     = rl.NewColor(35, 54, 51, 255)
	encyclopediaMuted   = rl.NewColor(75, 91, 83, 255)
	encyclopediaAccent  = rl.NewColor(47, 105, 91, 255)
	encyclopediaPaper   = rl.NewColor(248, 246, 238, 255)
	encyclopediaBorder  = rl.NewColor(194, 202, 186, 255)
	encyclopediaHover   = rl.NewColor(236, 241, 229, 255)
	encyclopediaCurrent = rl.NewColor(219, 234, 221, 255)
)

type encyclopediaBrowser struct {
	section   encyclopediaSection
	selection [2]encyclopediaSelection
}

type encyclopediaSelection struct {
	entry        string
	page         int
	detailScroll float32
}

func (entry EncyclopediaEntry) key() string {
	if entry.ID != "" {
		return entry.ID
	}
	return entry.Name
}

func (selection *encyclopediaSelection) selectEntry(entries []EncyclopediaEntry, index int) {
	selection.entry = entries[index].key()
	selection.page = index / encyclopediaRows
	selection.detailScroll = 0
}

func drawEncyclopediaTab(book rl.Rectangle, active bool) rl.Rectangle {
	const tabX, tabY = 516, 193
	width := float32(38)
	if active {
		width += 10
	}
	tab := rl.NewRectangle(book.X+tabX*bookScale, book.Y+tabY*bookScale, width, 36)
	hovered := rl.CheckCollisionPointRec(rl.GetMousePosition(), tab)
	fill, icon := encyclopediaPaper, encyclopediaInk
	if active {
		fill, icon = encyclopediaAccent, rl.White
	} else if hovered {
		fill = encyclopediaCurrent
	}
	rl.DrawRectangleRec(rl.NewRectangle(tab.X+2, tab.Y+3, tab.Width, tab.Height), pauseRule)
	rl.DrawRectangleRec(tab, fill)
	rl.DrawRectangleLinesEx(tab, 2, encyclopediaInk)
	x, y := tab.X+(tab.Width-20)/2, tab.Y+10
	rl.DrawRectangleLinesEx(rl.NewRectangle(x, y, 10, 15), 2, icon)
	rl.DrawRectangleLinesEx(rl.NewRectangle(x+9, y, 11, 15), 2, icon)
	rl.DrawRectangleRec(rl.NewRectangle(x+3, y+5, 4, 2), icon)
	rl.DrawRectangleRec(rl.NewRectangle(x+13, y+5, 4, 2), icon)
	rl.DrawRectangleRec(rl.NewRectangle(x+3, y+9, 4, 2), icon)
	rl.DrawRectangleRec(rl.NewRectangle(x+13, y+9, 4, 2), icon)
	if hovered {
		const label, size = "Encyclopedia", 16
		width := float32(rl.MeasureText(label, size)) + 18
		tip := rl.NewRectangle(tab.X+tab.Width+8, tab.Y+5, width, 26)
		if tip.X+tip.Width > float32(rl.GetScreenWidth()) {
			tip.X = tab.X - tip.Width - 8
		}
		rl.DrawRectangleRec(tip, encyclopediaInk)
		drawEncyclopediaCentered(label, tip, size, rl.White)
	}
	return tab
}

func (browser *encyclopediaBrowser) draw(book rl.Rectangle, buttons *types.ButtonList, view EncyclopediaView) {
	left, right := multiplayerPages(book)
	drawPauseHeading("Encyclopedia", left)
	for index, label := range [...]string{"Defeated enemies", "Discovered items"} {
		section := encyclopediaSection(index)
		const gap = 8
		width := (left.Width - gap) / 2
		tab := rl.NewRectangle(left.X+float32(index)*(width+gap), left.Y+78, width, 38)
		drawEncyclopediaSectionTab(tab, label, browser.section == section)
		*buttons = append(*buttons, types.Button{Rect: tab, Action: func() { browser.section = section }})
	}

	entries, emptyHeading, emptyNote := view.Enemies, "No enemies recorded", "Defeat an enemy in the dungeon to record it here."
	if browser.section == encyclopediaItems {
		entries, emptyHeading, emptyNote = view.Items, "No items recorded", "Obtain an item during a run to add it here."
	}
	if len(entries) == 0 {
		rl.DrawText(emptyHeading, int32(left.X), int32(left.Y+146), 23, encyclopediaInk)
		drawLobbyLines(left, 181, lobbyLines(emptyNote, 19, left.Width), 19, 25)
		return
	}

	selection := &browser.selection[browser.section]
	selected := slices.IndexFunc(entries, func(entry EncyclopediaEntry) bool { return entry.key() == selection.entry })
	lastPage := (len(entries) - 1) / encyclopediaRows
	if selected < 0 {
		selected = min(selection.page, lastPage) * encyclopediaRows
		selection.selectEntry(entries, selected)
	}
	selection.page = selected / encyclopediaRows
	first := selection.page * encyclopediaRows
	for index := first; index < min(first+encyclopediaRows, len(entries)); index++ {
		row := rl.NewRectangle(left.X, left.Y+132+float32(index-first)*48, left.Width, 42)
		drawEncyclopediaEntryRow(row, entries[index], index == selected)
		*buttons = append(*buttons, types.Button{Rect: row, Action: func() { selection.selectEntry(entries, index) }})
	}
	drawLobbyPagination(left, 432, selection.page, lastPage, buttons, func(page int) {
		selection.selectEntry(entries, page*encyclopediaRows)
	})
	selection.drawDetail(right, entries[selected])
}

func drawEncyclopediaSectionTab(rect rl.Rectangle, label string, active bool) {
	fill, ink, border := encyclopediaPaper, encyclopediaInk, encyclopediaBorder
	if active {
		fill, ink, border = encyclopediaAccent, rl.White, encyclopediaAccent
	} else if rl.CheckCollisionPointRec(rl.GetMousePosition(), rect) {
		fill = encyclopediaHover
	}
	rl.DrawRectangleRec(rect, fill)
	rl.DrawRectangleLinesEx(rect, 1, border)
	drawEncyclopediaCentered(label, rect, 18, ink)
}

func drawEncyclopediaEntryRow(row rl.Rectangle, entry EncyclopediaEntry, selected bool) {
	fill, border := encyclopediaPaper, encyclopediaBorder
	if selected {
		fill, border = encyclopediaCurrent, encyclopediaAccent
	} else if rl.CheckCollisionPointRec(rl.GetMousePosition(), row) {
		fill = encyclopediaHover
	}
	rl.DrawRectangleRec(row, fill)
	rl.DrawRectangleLinesEx(row, 1, border)
	if selected {
		rl.DrawRectangleRec(rl.NewRectangle(row.X, row.Y, 4, row.Height), encyclopediaAccent)
	}
	textX := row.X + 13
	if entry.DrawIcon != nil {
		entry.DrawIcon(rl.NewRectangle(row.X+9, row.Y+6, 30, 30))
		textX = row.X + 49
	}
	const textSize = 21
	name := lobbyLabel(entry.Name, textSize, row.X+row.Width-textX-24)
	rl.DrawText(name, int32(textX), int32(row.Y+11), textSize, encyclopediaInk)
	if selected {
		x, y := row.X+row.Width-15, row.Y+row.Height/2
		rl.DrawLineEx(rl.NewVector2(x-3, y-4), rl.NewVector2(x+1, y), 2, encyclopediaAccent)
		rl.DrawLineEx(rl.NewVector2(x+1, y), rl.NewVector2(x-3, y+4), 2, encyclopediaAccent)
	}
}

func (selection *encyclopediaSelection) drawDetail(page rl.Rectangle, entry EncyclopediaEntry) {
	drawPauseHeading(lobbyLabel(entry.Name, 42, page.Width), page)
	content := rl.NewRectangle(page.X, page.Y+80, page.Width, page.Height-124)
	const iconSize, bodySize, lineHeight, statHeight = 98, 20, 26, 34
	textX := content.X
	textWidth := content.Width - 12
	if entry.DrawIcon != nil {
		textX += iconSize + 14
		textWidth -= iconSize + 14
	}
	var lines []string
	if entry.Description != "" {
		lines = lobbyLines(entry.Description, bodySize, textWidth)
	}
	profileHeight := float32(len(lines) * lineHeight)
	if entry.DrawIcon != nil {
		profileHeight = max(profileHeight, iconSize)
	}
	statsY := profileHeight + 20
	contentHeight := statsY + float32(len(entry.Stats)*statHeight)
	overflow := max(0, contentHeight-content.Height)
	if rl.CheckCollisionPointRec(rl.GetMousePosition(), content) {
		selection.detailScroll -= rl.GetMouseWheelMove() * 48
	}
	selection.detailScroll = min(max(selection.detailScroll, 0), overflow)
	y := content.Y - selection.detailScroll
	rl.BeginScissorMode(int32(content.X), int32(content.Y), int32(content.Width), int32(content.Height))
	if entry.DrawIcon != nil {
		portrait := rl.NewRectangle(content.X, y, iconSize, iconSize)
		rl.DrawRectangleRec(portrait, encyclopediaPaper)
		rl.DrawRectangleLinesEx(portrait, 1, encyclopediaBorder)
		entry.DrawIcon(rl.NewRectangle(portrait.X+10, portrait.Y+10, portrait.Width-20, portrait.Height-20))
	}
	for index, line := range lines {
		rl.DrawText(line, int32(textX), int32(y+3+float32(index*lineHeight)), bodySize, encyclopediaMuted)
	}
	for index, stat := range entry.Stats {
		top := y + statsY + float32(index*statHeight)
		width := content.Width - 12
		rl.DrawRectangleRec(rl.NewRectangle(content.X, top, width, 1), encyclopediaBorder)
		const statSize = 18
		label := lobbyLabel(stat.Label, statSize, width*0.52-8)
		value := lobbyLabel(stat.Value, statSize, width*0.48-8)
		rl.DrawText(label, int32(content.X+3), int32(top+9), statSize, encyclopediaMuted)
		rl.DrawText(value, int32(content.X+width)-rl.MeasureText(value, statSize)-3, int32(top+9), statSize, encyclopediaInk)
	}
	rl.EndScissorMode()
	if overflow > 0 {
		height := max(26, content.Height*content.Height/contentHeight)
		x := content.X + content.Width - 4
		rl.DrawRectangleRec(rl.NewRectangle(x, content.Y, 4, content.Height), encyclopediaPaper)
		rl.DrawRectangleRec(rl.NewRectangle(x, content.Y+(content.Height-height)*selection.detailScroll/overflow, 4, height), encyclopediaAccent)
	}
}

func drawEncyclopediaCentered(label string, rect rl.Rectangle, size int32, color rl.Color) {
	label = lobbyLabel(label, size, rect.Width-12)
	x := rect.X + (rect.Width-float32(rl.MeasureText(label, size)))/2
	y := rect.Y + (rect.Height-float32(size))/2
	rl.DrawText(label, int32(x), int32(y), size, color)
}
