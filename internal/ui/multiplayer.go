package ui

import (
	"strconv"
	"strings"
	"unicode"

	"game/internal/types"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type serverField int

const (
	noServerField serverField = iota
	addressField
	portField
	passwordField
)

var (
	serverInk       = rl.NewColor(49, 45, 34, 255)
	serverQuietInk  = rl.NewColor(101, 83, 58, 255)
	serverBorder    = rl.NewColor(151, 124, 84, 255)
	serverPaper     = rl.NewColor(246, 232, 198, 255)
	serverFieldFill = rl.NewColor(255, 248, 229, 255)
	serverGreen     = rl.NewColor(46, 70, 57, 255)
	serverHighlight = rl.NewColor(217, 227, 199, 255)
)

type serverInput struct {
	value     []rune
	caret     int
	selectAll bool
}

type OnlinePlayer struct {
	ID     string
	Name   string
	Self   bool
	InRoom bool
}

type LobbyInvitation struct {
	ID   string
	From string
}

type SocialView struct {
	Players   []OnlinePlayer
	Invites   []LobbyInvitation
	InRoom    bool
	Status    string
	OnInvite  func(playerID string)
	OnAccept  func(inviteID string)
	OnDecline func(inviteID string)
	OnLeave   func()
}

type MultiplayerMenu struct {
	Connected    bool
	Connecting   bool
	Status       string
	OnJoin       func(host string, port int, password string)
	OnDisconnect func()
	Social       SocialView

	fields           [3]serverInput
	focus            serverField
	connectionPage   bool
	selectedPlayerID string
	playersPage      int
	invitesPage      int
}

func NewMultiplayerMenu() MultiplayerMenu {
	menu := MultiplayerMenu{}
	menu.SetEndpoint("127.0.0.1", 3000, "")
	return menu
}

func (menu *MultiplayerMenu) SetEndpoint(host string, port int, password string) {
	*menu.input(addressField) = serverInput{value: []rune(host)}
	*menu.input(portField) = serverInput{value: []rune(strconv.Itoa(port))}
	*menu.input(passwordField) = serverInput{value: []rune(password)}
}

func (menu *MultiplayerMenu) Editing() bool {
	return menu.connectionPage && menu.focus != noServerField && !menu.Connected && !menu.Connecting
}

func (menu *MultiplayerMenu) Blur() {
	menu.focus = noServerField
}

func (menu *MultiplayerMenu) input(field serverField) *serverInput {
	return &menu.fields[field-addressField]
}

func (menu *MultiplayerMenu) focusField(field serverField) {
	menu.focus = field
	input := menu.input(field)
	input.caret = len(input.value)
	input.selectAll = false
}

func (menu *MultiplayerMenu) HandleInput() {
	if !menu.connectionPage || menu.Connected || menu.Connecting {
		return
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		menu.Blur()
	}
	if rl.IsKeyPressed(rl.KeyTab) {
		next := menu.focus + 1
		if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
			next = menu.focus - 1
		}
		if next < addressField {
			next = passwordField
		}
		if next > passwordField {
			next = addressField
		}
		menu.focusField(next)
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		menu.join()
		return
	}
	if !menu.Editing() {
		return
	}

	input := menu.input(menu.focus)
	ctrl := (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && !rl.IsKeyDown(rl.KeyRightAlt)
	switch {
	case ctrl && rl.IsKeyPressed(rl.KeyA):
		input.selectAll = true
	case ctrl && rl.IsKeyPressed(rl.KeyV):
		input.insert(menu.focus, rl.GetClipboardText())
	case serverKeyRepeated(rl.KeyBackspace):
		input.erase(true)
	case serverKeyRepeated(rl.KeyDelete):
		input.erase(false)
	case serverKeyRepeated(rl.KeyLeft):
		if input.caret > 0 {
			input.caret--
		}
		input.selectAll = false
	case serverKeyRepeated(rl.KeyRight):
		if input.caret < len(input.value) {
			input.caret++
		}
		input.selectAll = false
	case rl.IsKeyPressed(rl.KeyHome):
		input.caret = 0
		input.selectAll = false
	case rl.IsKeyPressed(rl.KeyEnd):
		input.caret = len(input.value)
		input.selectAll = false
	}

	for char := rl.GetCharPressed(); char != 0; char = rl.GetCharPressed() {
		if !ctrl {
			input.insert(menu.focus, string(rune(char)))
		}
	}
}

func serverKeyRepeated(key int32) bool {
	return rl.IsKeyPressed(key) || rl.IsKeyPressedRepeat(key)
}

func (input *serverInput) insert(field serverField, text string) {
	limit := 255
	if field == portField {
		limit = 5
	}
	for _, char := range text {
		if !unicode.IsPrint(char) || (field == addressField && unicode.IsSpace(char)) ||
			(field == portField && (char < '0' || char > '9')) {
			continue
		}
		if input.selectAll {
			input.value = input.value[:0]
			input.caret = 0
			input.selectAll = false
		}
		if len(input.value) >= limit {
			return
		}
		input.value = append(input.value, 0)
		copy(input.value[input.caret+1:], input.value[input.caret:])
		input.value[input.caret] = char
		input.caret++
	}
}

func (input *serverInput) erase(backward bool) {
	if input.selectAll {
		input.value = input.value[:0]
		input.caret = 0
		input.selectAll = false
		return
	}
	offset := input.caret
	if backward {
		offset--
	}
	if offset >= 0 && offset < len(input.value) {
		input.value = append(input.value[:offset], input.value[offset+1:]...)
		input.caret = offset
	}
}

func (menu *MultiplayerMenu) join() {
	host := string(menu.input(addressField).value)
	if host == "" {
		menu.Status = "Enter a hostname or IP address."
		menu.focusField(addressField)
		return
	}
	port, err := strconv.Atoi(string(menu.input(portField).value))
	if err != nil || port < 1 || port > 65535 {
		menu.Status = "Enter a port between 1 and 65535."
		menu.focusField(portField)
		return
	}
	if menu.OnJoin != nil {
		menu.Blur()
		menu.OnJoin(host, port, string(menu.input(passwordField).value))
	}
}

var globePixels = [...]string{
	"....#####....",
	"..##.#.#.##..",
	".#...#.#...#.",
	".#..#...#..#.",
	"#...#...#...#",
	"#...#...#...#",
	"#############",
	"#...#...#...#",
	"#...#...#...#",
	".#..#...#..#.",
	".#...#.#...#.",
	"..##.#.#.##..",
	"....#####....",
}

func drawMultiplayerTab(texture rl.Texture2D, book rl.Rectangle, active bool) rl.Rectangle {
	const tabX, tabY = 516, 166
	width := float32(19)
	if active {
		width += 5
		// The atlas settings page has the extended silhouette for this tab.
		source := rl.NewRectangle(1892, 757, 26, 20)
		destination := rl.NewRectangle(book.X+tabX*bookScale, book.Y+(tabY-1)*bookScale, 26*bookScale, 20*bookScale)
		rl.DrawTexturePro(texture, source, destination, rl.Vector2{}, 0, rl.White)
	}

	tab := rl.NewRectangle(book.X+(tabX+1)*bookScale, book.Y+tabY*bookScale, width*bookScale, 18*bookScale)
	// Cover the baked settings glyph, keeping the atlas border and its pixel fringe.
	interior := rl.NewRectangle(tab.X+bookScale, tab.Y+bookScale, (width-2)*bookScale, 16*bookScale)
	paper := rl.White
	if rl.CheckCollisionPointRec(rl.GetMousePosition(), tab) {
		paper = rl.NewColor(235, 235, 235, 255)
	}
	rl.DrawRectangleRec(interior, paper)

	x := int32(interior.X) + (int32(width-2)-int32(len(globePixels[0])))/2*bookScale
	y := int32(interior.Y) + (16-int32(len(globePixels)))/2*bookScale
	for row, pixels := range globePixels {
		for column, pixel := range pixels {
			if pixel == '#' {
				rl.DrawRectangle(x+int32(column)*bookScale, y+int32(row)*bookScale, bookScale, bookScale, rl.Black)
			}
		}
	}
	return tab
}

func (menu *MultiplayerMenu) draw(book rl.Rectangle, buttons *types.ButtonList) {
	if menu.connectionPage {
		menu.drawConnection(book, buttons)
		return
	}
	left, right := multiplayerPages(book)
	menu.drawSocial(left, right, buttons, nil)
	if menu.OnJoin != nil || menu.OnDisconnect != nil {
		drawPauseButton(pauseRow(left, 435), "Connection", false, buttons, func() {
			menu.connectionPage = true
			menu.Blur()
		})
	}
}

func multiplayerPages(book rl.Rectangle) (rl.Rectangle, rl.Rectangle) {
	const margin = 68
	left := rl.NewRectangle(book.X+margin, book.Y+106, bookSpreadWidth*bookScale/2-2*margin, book.Height-106)
	right := left
	right.X += bookSpreadWidth * bookScale / 2
	return left, right
}

func (menu *MultiplayerMenu) drawSocial(left, right rl.Rectangle, buttons *types.ButtonList, back func()) {
	drawPauseHeading("Online players", left)
	drawPauseHeading("Invitations", right)

	status := menu.Social.Status
	if status == "" && !menu.Connected {
		status = menu.Status
	}
	if menu.Connected {
		menu.drawPlayers(left, buttons)
		menu.drawInvitations(right, buttons)
		if status != "" {
			lines := lobbyLines(status, 18, right.Width)
			drawLobbyLines(right, 384, lines[:min(len(lines), 2)], 18, 22)
		}
	} else {
		label := "Offline"
		if menu.Connecting {
			label = "Connecting..."
		}
		drawLobbyLines(left, 92, []string{label}, 22, 30)
		if status != "" && status != label && status != label+"." {
			lines := lobbyLines(status, 20, left.Width)
			drawLobbyLines(left, 133, lines[:min(len(lines), 10)], 20, 25)
		}
	}

	footer := pauseRow(right, 435)
	leave := menu.Connected && menu.Social.InRoom && menu.Social.OnLeave != nil
	if back != nil && leave {
		leftButton := footer
		leftButton.Width = (footer.Width - 12) / 2
		footer.X += leftButton.Width + 12
		footer.Width = leftButton.Width
		drawPauseButton(leftButton, "Leave lobby", false, buttons, menu.Social.OnLeave)
	} else if leave {
		drawPauseButton(footer, "Leave lobby", false, buttons, menu.Social.OnLeave)
	}
	if back != nil {
		drawPauseButton(footer, "Back", false, buttons, back)
	}
}

func (menu *MultiplayerMenu) drawPlayers(page rl.Rectangle, buttons *types.ButtonList) {
	players := menu.Social.Players
	if len(players) == 0 {
		drawLobbyLines(page, 92, []string{"No players online."}, 22, 30)
		return
	}
	const rows = 5
	last := (len(players) - 1) / rows
	menu.playersPage = min(menu.playersPage, last)
	first := menu.playersPage * rows
	visible := players[first:min(first+rows, len(players))]
	inviteable := false
	for index, player := range visible {
		label := player.Name
		if label == "" {
			label = player.ID
		}
		if player.Self {
			label += " (you)"
		}
		if !player.Self && !player.InRoom {
			inviteable = true
		}
		rect := pauseRow(page, float32(86+index*48))
		drawPauseButton(rect, lobbyLabel(label, 22, rect.Width-24), player.ID == menu.selectedPlayerID, buttons, func() {
			menu.selectedPlayerID = player.ID
		})
	}
	drawLobbyPagination(page, 326, menu.playersPage, last, buttons, func(page int) {
		menu.playersPage = page
		menu.selectedPlayerID = ""
	})

	onInvite := menu.Social.OnInvite
	for _, player := range visible {
		if player.ID != menu.selectedPlayerID || player.Self {
			continue
		}
		switch {
		case player.InRoom:
			drawLobbyLines(page, 394, []string{"Already in a lobby."}, 18, 22)
		case onInvite != nil:
			drawPauseButton(pauseRow(page, 378), "Invite selected player", true, buttons, func() {
				onInvite(player.ID)
			})
		}
		return
	}
	if inviteable && onInvite != nil {
		drawLobbyLines(page, 394, []string{"Select a player to invite."}, 18, 22)
	}
}

func (menu *MultiplayerMenu) drawInvitations(page rl.Rectangle, buttons *types.ButtonList) {
	invites := menu.Social.Invites
	if len(invites) == 0 {
		drawLobbyLines(page, 92, []string{"No pending invitations."}, 22, 30)
		return
	}
	const rows = 3
	last := (len(invites) - 1) / rows
	menu.invitesPage = min(menu.invitesPage, last)
	first := menu.invitesPage * rows
	for index := first; index < min(first+rows, len(invites)); index++ {
		invite := invites[index]
		top := float32(88 + (index-first)*83)
		drawLobbyLines(page, top, []string{lobbyLabel(invite.From, 22, page.Width)}, 22, 30)
		action := pauseRow(page, top+27)
		action.Width = (page.Width - 12) / 2
		if menu.Social.OnAccept != nil {
			drawPauseButton(action, "Accept", true, buttons, func() { menu.Social.OnAccept(invite.ID) })
		}
		action.X += action.Width + 12
		if menu.Social.OnDecline != nil {
			drawPauseButton(action, "Decline", false, buttons, func() { menu.Social.OnDecline(invite.ID) })
		}
	}
	drawLobbyPagination(page, 326, menu.invitesPage, last, buttons, func(page int) {
		menu.invitesPage = page
	})
}

func (menu *MultiplayerMenu) drawConnection(book rl.Rectangle, buttons *types.ButtonList) {
	x, y := book.X+68, book.Y+86
	rl.DrawText("Connection", int32(x), int32(y+16), 42, serverInk)
	rl.DrawLine(int32(x), int32(y+60), int32(x+374), int32(y+60), serverBorder)
	drawPauseButton(rl.NewRectangle(x, y+428, 374, 44), "Back", false, buttons, func() {
		menu.connectionPage = false
		menu.Blur()
	})

	status := menu.Status
	statusX, statusY := book.X+575, y+110
	action := rl.NewRectangle(x, y+299, 374, 48)
	label, enabled, callback := "Join server", true, menu.join
	if menu.Connected {
		label, callback = "Disconnect", menu.OnDisconnect
		statusX, statusY = x, y+99
		action.Y = y + 168
		if status == "" {
			status = "Connected to server."
		}
	} else {
		editable := !menu.Connecting
		menu.drawField(addressField, "Server address", rl.NewRectangle(x, y+112, 374, 48), editable, buttons)
		menu.drawField(portField, "Port", rl.NewRectangle(x, y+211, 100, 48), editable, buttons)
		menu.drawField(passwordField, "Password (optional)", rl.NewRectangle(x+124, y+211, 250, 48), editable, buttons)
		if menu.Connecting {
			label, callback = "Cancel connection", menu.OnDisconnect
			if callback == nil {
				label, enabled = "Connecting...", false
			}
		} else {
			rl.DrawText("Tab  Next field     Enter  Join", int32(x), int32(y+363), 18, serverQuietInk)
		}
	}
	fill := serverGreen
	if !enabled {
		fill = serverQuietInk
	} else if rl.CheckCollisionPointRec(rl.GetMousePosition(), action) {
		fill = rl.NewColor(61, 93, 74, 255)
	}
	rl.DrawRectangleRec(action, fill)
	drawServerButtonText(label, action, serverFieldFill)
	if enabled && callback != nil {
		*buttons = append(*buttons, types.Button{Rect: action, Action: callback})
	}
	if status != "" {
		drawServerStatus(status, statusX, statusY)
	}
}

func (menu *MultiplayerMenu) drawField(field serverField, label string, rect rl.Rectangle, editable bool, buttons *types.ButtonList) {
	rl.DrawText(label, int32(rect.X), int32(rect.Y)-27, 21, serverInk)
	fill, border := serverFieldFill, serverBorder
	focused := editable && menu.focus == field
	if focused {
		border = serverGreen
	} else if !editable {
		fill = serverPaper
	}
	rl.DrawRectangleRec(rect, fill)
	rl.DrawRectangleLinesEx(rect, 2, border)

	input := menu.input(field)
	value := input.value
	if field == passwordField {
		value = []rune(strings.Repeat("*", len(value)))
	}
	x, y := int32(rect.X)+12, int32(rect.Y)+11
	width := int32(rect.Width) - 24
	const size = 25
	textX := x
	if focused {
		caretX := rl.MeasureText(string(value[:input.caret]), size)
		if caretX > width-2 {
			textX -= caretX - (width - 2)
		}
	}

	rl.BeginScissorMode(x, y-3, width, size+6)
	if focused && input.selectAll {
		rl.DrawRectangle(textX, y-3, rl.MeasureText(string(value), size), size+6, serverHighlight)
	}
	rl.DrawText(string(value), textX, y, size, serverInk)
	if focused && !input.selectAll && int(rl.GetTime()*2)%2 == 0 {
		caretX := textX + rl.MeasureText(string(value[:input.caret]), size)
		rl.DrawRectangle(caretX, y, 2, size, serverGreen)
	}
	rl.EndScissorMode()

	if editable {
		*buttons = append(*buttons, types.Button{Rect: rect, Action: func() { menu.focusField(field) }})
	}
}

func drawServerButtonText(label string, rect rl.Rectangle, color rl.Color) {
	const size = 22
	x := (rect.Width - float32(rl.MeasureText(label, size))) / 2
	y := (rect.Height - size) / 2
	rl.DrawText(label, int32(rect.X+x), int32(rect.Y+y), size, color)
}

func drawServerStatus(status string, x, y float32) {
	const width, height, size = 390, 180, 22
	rl.BeginScissorMode(int32(x), int32(y), width, height)
	var line string
	for _, word := range strings.Fields(status) {
		if line != "" && rl.MeasureText(line+" "+word, size) > width {
			rl.DrawText(line, int32(x), int32(y), size, serverInk)
			y += 31
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	rl.DrawText(line, int32(x), int32(y), size, serverInk)
	rl.EndScissorMode()
}
