package client

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	chatSize     = 20
	chatSpacing  = 1
	chatLifetime = 6000
)

func (g *game) loadChatFont() {
	g.chatFont = rl.GetFontDefault()
	paths := []string{"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"}
	if windows := os.Getenv("WINDIR"); windows != "" {
		paths = append(paths, filepath.Join(windows, "Fonts", "segoeui.ttf"))
	}
	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		var glyphs []rune
		for codepoint := rune(32); codepoint <= 0x24f; codepoint++ {
			glyphs = append(glyphs, codepoint)
		}
		font := rl.LoadFontEx(path, chatSize, glyphs)
		if rl.IsFontReady(font) {
			g.chatFont = font
			return
		}
	}
}

func (g *game) unloadChatFont() {
	if g.chatFont.Texture.ID != rl.GetFontDefault().Texture.ID && rl.IsFontReady(g.chatFont) {
		rl.UnloadFont(g.chatFont)
	}
}

func (g *game) closeChat() {
	g.chatOpen, g.chatDraft, g.chatError = false, nil, ""
}

func (g *game) readChat() {
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		text := strings.TrimSpace(string(g.chatDraft))
		if text == "" || g.online.Chat(text) {
			g.closeChat()
		} else {
			g.chatError = "Waiting for the server. Try again."
		}
		return
	}
	if (rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace)) && len(g.chatDraft) != 0 {
		g.chatDraft = g.chatDraft[:len(g.chatDraft)-1]
	}
	for char := rl.GetCharPressed(); char != 0; char = rl.GetCharPressed() {
		if unicode.IsPrint(rune(char)) && len(g.chatDraft) < protocol.MaxChatRunes {
			g.chatDraft = append(g.chatDraft, rune(char))
		}
	}
}

func (g *game) drawChat(players []protocol.PlayerState) {
	g.drawChatBubble(g.onlineState.ID, g.playerDest.X, g.playerDest.Y)
	for _, player := range players {
		if player.World == g.zone {
			g.drawChatBubble(player.ID, player.X, player.Y)
		}
	}
	if !g.chatOpen {
		return
	}
	const width, height = 560, 44
	x, y := (int32(rl.GetScreenWidth())-width)/2, int32(rl.GetScreenHeight())-84
	if g.dungeonFloor != nil {
		y -= combatHUDHeight
	}
	rl.DrawRectangle(x, y, width, height, rl.NewColor(18, 30, 36, 245))
	rl.DrawText("/", x+12, y+11, 22, rl.RayWhite)
	text := string(g.chatDraft)
	textX := float32(x + 35)
	const textWidth = width - 49
	scroll := max(float32(0), g.chatTextWidth(text)+2-textWidth)
	rl.BeginScissorMode(int32(textX), y+5, textWidth, height-10)
	rl.DrawTextEx(g.chatFont, text, rl.NewVector2(textX-scroll, float32(y+12)), chatSize, chatSpacing, rl.RayWhite)
	caretX := textX + g.chatTextWidth(text) - scroll
	rl.DrawRectangle(int32(caretX)+1, y+12, 1, chatSize, rl.RayWhite)
	rl.EndScissorMode()
	hint := "Enter  Send    Esc  Cancel"
	if g.chatError != "" {
		hint = g.chatError
	}
	rl.DrawText(hint, x+12, y+height+6, 16, rl.RayWhite)
}

func (g *game) drawChatBubble(id string, x, y float32) {
	message, ok := g.onlineState.Chat[id]
	if !ok || message.World != g.zone || g.networkClock()-message.ServerTime > chatLifetime {
		return
	}
	lines := g.chatLines(message.Text, 270)
	if len(lines) == 0 {
		return
	}
	width := float32(0)
	for _, line := range lines {
		width = max(width, g.chatTextWidth(line))
	}
	width += 20
	height := float32(len(lines)*24 + 14)
	anchorHeight := float32(24)
	if g.elevatedDungeon() {
		anchorHeight = 38
	}
	anchor := rl.GetWorldToScreen2D(rl.NewVector2(x, y-anchorHeight), g.camera)
	left := max(float32(4), min(anchor.X-width/2, float32(rl.GetScreenWidth())-width-4))
	top := max(float32(4), anchor.Y-height-12)
	rect := rl.NewRectangle(left, top, width, height)
	ink := rl.NewColor(21, 33, 38, 255)
	paper := rl.NewColor(255, 250, 233, 255)
	rl.DrawRectangleRec(rect, paper)
	rl.DrawRectangleLinesEx(rect, 2, ink)
	tailX := max(left+10, min(anchor.X, left+width-10))
	rl.DrawTriangle(
		rl.NewVector2(tailX-6, top+height-2),
		rl.NewVector2(tailX, top+height+7),
		rl.NewVector2(tailX+6, top+height-2), paper,
	)
	for index, line := range lines {
		position := rl.NewVector2(left+(width-g.chatTextWidth(line))/2, top+7+float32(index*24))
		rl.DrawTextEx(g.chatFont, line, position, chatSize, chatSpacing, ink)
	}
}

func (g *game) chatTextWidth(text string) float32 {
	return rl.MeasureTextEx(g.chatFont, text, chatSize, chatSpacing).X
}

func (g *game) chatLines(text string, width float32) []string {
	var lines []string
	var line string
	for _, word := range strings.Fields(text) {
		if line != "" {
			if candidate := line + " " + word; g.chatTextWidth(candidate) <= width {
				line = candidate
				continue
			}
			lines = append(lines, line)
			line = ""
		}
		for _, character := range word {
			candidate := line + string(character)
			if line != "" && g.chatTextWidth(candidate) > width {
				lines = append(lines, line)
				line = string(character)
			} else {
				line = candidate
			}
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
