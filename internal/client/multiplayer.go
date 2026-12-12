package client

import (
	"context"
	"time"

	"game/internal/gameclient"
	"game/internal/protocol"
	"game/internal/ui"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) connect(address gameclient.OnlineAddress) {
	leftRoom := g.onlineState.Room != ""
	g.disconnect()
	if leftRoom {
		g.enterWorld(protocol.WorldLobby)
	}
	g.joinMenu.SetEndpoint(address.Host, address.Port, address.Password)
	g.joinMenu.Connecting = true
	g.online = gameclient.StartOnline(context.Background(), address, g.name)
	g.pollOnline()
}

func (g *game) joinServer(host string, port int, password string) {
	g.connect(gameclient.OnlineAddress{Host: host, Port: port, Password: password})
}

func (g *game) disconnect() {
	if g.online != nil {
		g.online.Close()
		g.online = nil
	}
	if g.localLobby != nil {
		g.localLobby.Close()
		g.localLobby = nil
	}
	g.waitingToEnterDungeon = false
	g.dungeonEntryUntil = time.Time{}
	g.onlineState = gameclient.OnlineSnapshot{}
	g.lastPosition = protocol.PlayerState{}
	g.chatOpen, g.chatDraft = false, nil
	g.joinMenu.Connected = false
	g.joinMenu.Connecting = false
	g.joinMenu.Status = "Offline. Playing solo."
	g.joinMenu.Social = ui.SocialView{Status: g.joinMenu.Status}
}

func (g *game) pollOnline() {
	if g.online == nil {
		return
	}
	previous := g.onlineState
	g.onlineState = g.online.Snapshot()
	state := g.onlineState
	roomChanged := state.Room != previous.Room
	if roomChanged {
		g.lastPosition = protocol.PlayerState{}
		g.chatOpen, g.chatDraft = false, nil
	}
	switch {
	case state.Room == "" && previous.Room != "":
		g.enterWorld(protocol.WorldLobby)
	case state.Room != "" && state.Dungeon != nil:
		if state.World != g.zone || roomChanged || g.dungeonFloor == nil || state.Dungeon.Seed != g.dungeonFloor.Seed {
			g.enterDungeon(state.World, state.Dungeon)
		}
	case state.Room != "" && (state.World == protocol.WorldLobby || state.World == protocol.WorldPractice):
		if state.World != g.zone || (roomChanged && state.Host != state.ID) {
			g.enterWorld(state.World)
		}
	}
	correction := state.DungeonCorrection
	if g.dungeonFloor != nil && !g.dungeonPlayerDown() && correction.Seq != 0 && correction.Seq != previous.DungeonCorrection.Seq &&
		correction.World == g.zone {
		g.playerDest.X, g.playerDest.Y = correction.X, correction.Y
		g.lastPosition = protocol.PlayerState{}
		g.updateCamera()
	}
	g.updateDungeonEntry(previous)
	g.notifyDungeonRoomSeal(previous)
	g.dungeonMap.revealClearedFloor(g.dungeonFloor, state.Combat)
	if state.VersionMismatch && !previous.VersionMismatch {
		g.finishDungeonEntry(state.Status)
	}
	if !roomChanged && state.World == previous.World && state.Combat != nil && previous.Combat != nil {
		current, before := state.Combat.Vitals, previous.Combat.Vitals
		if current.HP < before.HP || current.Armor < before.Armor {
			g.playerHurtUntil = time.UnixMilli(g.dungeonClock()).Add(180 * time.Millisecond)
		}
	}
	if g.dungeonFloor != nil && state.CommandErrorVersion != previous.CommandErrorVersion && state.CommandError != "" {
		g.notify(state.CommandError)
	}

	players := make([]ui.OnlinePlayer, 0, len(state.Presence))
	for _, player := range state.Presence {
		if player.Online {
			players = append(players, ui.OnlinePlayer{
				ID: player.ID, Name: player.Name, Self: player.ID == state.ID, InRoom: player.Room != "",
			})
		}
	}
	invites := make([]ui.LobbyInvitation, 0, len(state.Invites))
	for _, invitation := range state.Invites {
		invites = append(invites, ui.LobbyInvitation{ID: invitation.InviteID, From: invitation.Name})
	}
	g.joinMenu.Connected = state.Online
	g.joinMenu.Connecting = false
	g.joinMenu.Status = state.Status
	g.joinMenu.Social = ui.SocialView{
		Players:   players,
		Invites:   invites,
		InRoom:    state.Room != "",
		Status:    state.Status,
		OnInvite:  func(id string) { g.online.Invite(id) },
		OnAccept:  func(id string) { g.online.Accept(id) },
		OnDecline: func(id string) { g.online.Decline(id) },
		OnLeave:   func() { g.online.Leave() },
	}
}

func (g *game) publishPosition() {
	if g.online == nil || g.onlineState.Room == "" {
		return
	}
	position := g.position()
	if position != g.lastPosition {
		g.online.SendPosition(protocol.Message{
			Room: g.onlineState.Room, World: position.World,
			X: position.X, Y: position.Y, Moving: position.Moving, Direction: position.Direction,
		})
		g.lastPosition = position
	}
}

func (g *game) networkClock() int64 {
	if g.onlineState.ServerNow != 0 && g.onlineState.Room != "" {
		return g.onlineState.ServerNow
	}
	return time.Now().UnixMilli()
}

func (g *game) drawOnlineNotice() {
	if g.pause.IsOpen() || g.inventoryOpen || g.lobbyMenu.IsOpen() || g.chatOpen {
		return
	}
	notice := ""
	switch {
	case !g.onlineState.Online && g.onlineState.Room != "":
		notice = "Connection lost. Reconnecting..."
	case time.Now().Before(g.noticeUntil):
		notice = g.actionNotice
	case len(g.onlineState.Invites) != 0:
		notice = "Lobby invite received. Open the Multiplayer tab."
	}
	if notice != "" {
		y := int32(rl.GetScreenHeight()) - 60
		if g.dungeonFloor != nil {
			y -= combatHUDHeight
		}
		drawGameNotice(notice, y)
	}
}

func (g *game) notify(message string) {
	g.actionNotice = message
	g.noticeUntil = time.Now().Add(4 * time.Second)
}

func drawGameNotice(notice string, y int32) {
	width := rl.MeasureText(notice, 20)
	x := (int32(rl.GetScreenWidth()) - width) / 2
	rl.DrawRectangle(x-16, y-10, width+32, 40, rl.NewColor(25, 39, 28, 235))
	rl.DrawText(notice, x, y, 20, rl.RayWhite)
}
