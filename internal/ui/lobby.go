package ui

import (
	"fmt"
	"strings"

	"game/internal/types"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type LobbyPage uint8

const (
	lobbyClosed LobbyPage = iota
	LobbyStart
	LobbyMailbox
	LobbyInvite
)

type LobbyNotice struct {
	Title string
	Body  string
}

type LobbyView struct {
	Notices     []LobbyNotice
	Start       func()
	Status      string
	Connected   bool
	Multiplayer *MultiplayerMenu
}

type LobbyMenu struct {
	page       LobbyPage
	selected   int
	mailPage   int
	noticePage int
}

func (menu *LobbyMenu) Open(page LobbyPage) {
	*menu = LobbyMenu{page: page}
}

func (menu *LobbyMenu) Close() {
	*menu = LobbyMenu{}
}

func (menu *LobbyMenu) IsOpen() bool {
	return menu.page != lobbyClosed
}

func (menu *LobbyMenu) Draw(texture rl.Texture2D, buttons *types.ButtonList, view LobbyView) {
	if !menu.IsOpen() {
		return
	}

	rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), pauseShade)
	book := drawBook(texture, blankBookOrigin, bookSpreadWidth)
	left, right := multiplayerPages(book)
	switch menu.page {
	case LobbyStart:
		menu.drawStart(left, right, buttons, view)
	case LobbyMailbox:
		menu.drawMailbox(left, right, buttons, view.Notices)
	case LobbyInvite:
		menu.drawInvite(left, right, buttons, view)
	}
}

func (menu *LobbyMenu) drawStart(left, right rl.Rectangle, buttons *types.ButtonList, view LobbyView) {
	drawPauseHeading("Start Game", left)
	if view.Start != nil {
		drawPauseButton(pauseRow(left, 92), "Start run", true, buttons, view.Start)
	}
	drawPauseButton(pauseRow(left, 394), "Back", false, buttons, menu.Close)

	if view.Status != "" {
		drawPauseHeading("Run", right)
		drawLobbyLines(right, 92, lobbyLines(view.Status, 22, right.Width), 22, 30)
	} else if view.Connected && view.Start == nil {
		drawPauseHeading("Run", right)
		drawLobbyLines(right, 92, lobbyLines("Waiting for the lobby host to start.", 22, right.Width), 22, 30)
	}
}

func (menu *LobbyMenu) drawInvite(left, right rl.Rectangle, buttons *types.ButtonList, view LobbyView) {
	multiplayer := view.Multiplayer
	if multiplayer == nil {
		multiplayer = &MultiplayerMenu{Connected: view.Connected}
	}
	multiplayer.drawSocial(left, right, buttons, menu.Close)
}

func (menu *LobbyMenu) drawMailbox(left, right rl.Rectangle, buttons *types.ButtonList, notices []LobbyNotice) {
	drawPauseHeading("Mailbox", left)
	drawPauseButton(pauseRow(left, 394), "Back", false, buttons, menu.Close)
	if len(notices) == 0 {
		drawLobbyLines(left, 92, []string{"No messages."}, 22, 30)
		return
	}

	const rows = 5
	menu.selected = min(menu.selected, len(notices)-1)
	menu.mailPage = min(menu.mailPage, (len(notices)-1)/rows)
	first := menu.mailPage * rows
	for index := first; index < min(first+rows, len(notices)); index++ {
		rect := pauseRow(left, float32(86+(index-first)*48))
		label := lobbyLabel(notices[index].Title, 22, rect.Width-24)
		drawPauseButton(rect, label, index == menu.selected, buttons, func() {
			menu.selected = index
			menu.noticePage = 0
		})
	}
	drawLobbyPagination(left, 334, menu.mailPage, (len(notices)-1)/rows, buttons, func(page int) {
		menu.mailPage = page
		menu.selected = page * rows
		menu.noticePage = 0
	})

	notice := notices[menu.selected]
	title := lobbyLabel(notice.Title, 30, right.Width)
	rl.DrawText(title, int32(right.X), int32(right.Y+9), 30, pauseInk)
	rl.DrawRectangleRec(rl.NewRectangle(right.X, right.Y+59, right.Width, 2), pauseRule)
	body := notice.Body
	if title != notice.Title {
		body = notice.Title + "\n\n" + body
	}
	lines := lobbyLines(body, 22, right.Width)
	const linesPerPage = 11
	lastPage := (len(lines) - 1) / linesPerPage
	menu.noticePage = min(menu.noticePage, lastPage)
	firstLine := menu.noticePage * linesPerPage
	drawLobbyLines(right, 82, lines[firstLine:min(firstLine+linesPerPage, len(lines))], 22, 27)
	drawLobbyPagination(right, 394, menu.noticePage, lastPage, buttons, func(page int) {
		menu.noticePage = page
	})
}

func drawLobbyPagination(page rl.Rectangle, top float32, current, last int, buttons *types.ButtonList, selectPage func(int)) {
	if last == 0 {
		return
	}
	rect := rl.NewRectangle(page.X, page.Y+top, 112, 44)
	if current > 0 {
		drawPauseButton(rect, "Previous", false, buttons, func() { selectPage(current - 1) })
	}
	if current < last {
		rect.X = page.X + page.Width - rect.Width
		drawPauseButton(rect, "Next", false, buttons, func() { selectPage(current + 1) })
	}
	label := fmt.Sprintf("%d / %d", current+1, last+1)
	x := page.X + (page.Width-float32(rl.MeasureText(label, 18)))/2
	rl.DrawText(label, int32(x), int32(page.Y+top+13), 18, pauseInk)
}

func drawLobbyLines(page rl.Rectangle, top float32, lines []string, size int32, lineHeight float32) {
	for index, line := range lines {
		rl.DrawText(line, int32(page.X), int32(page.Y+top+float32(index)*lineHeight), size, pauseInk)
	}
}

func lobbyLabel(value string, size int32, width float32) string {
	if float32(rl.MeasureText(value, size)) <= width {
		return value
	}
	runes := []rune(value)
	for len(runes) > 0 && float32(rl.MeasureText(string(runes)+"...", size)) > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "..."
}

func lobbyLines(value string, size int32, width float32) []string {
	var lines []string
	fits := func(line string) bool { return float32(rl.MeasureText(line, size)) <= width }
	for _, paragraph := range strings.Split(value, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			if line != "" {
				if candidate := line + " " + word; fits(candidate) {
					line = candidate
					continue
				}
				lines = append(lines, line)
				line = ""
			}
			if fits(word) {
				line = word
				continue
			}
			for _, letter := range word {
				if candidate := line + string(letter); line != "" && !fits(candidate) {
					lines = append(lines, line)
					line = string(letter)
				} else {
					line = candidate
				}
			}
		}
		lines = append(lines, line)
	}
	return lines
}
