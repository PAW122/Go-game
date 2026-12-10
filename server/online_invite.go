package server

import (
	"fmt"
	"time"

	"game/internal/protocol"
)

const (
	inviteInterval = 750 * time.Millisecond
	inviteLifetime = time.Minute
)

type onlineInvite struct {
	id       string
	from, to *onlinePlayer
	timer    *time.Timer
}

func (h *onlineHub) sendInvite(from, to *onlinePlayer) {
	now := time.Now()
	if now.Sub(from.lastInvite) < inviteInterval {
		return
	}
	from.lastInvite = now
	if from.room != nil && from.room.dungeon != nil {
		from.showError("Return to the lobby before inviting players")
		return
	}
	if to == nil || to == from || to.session == nil || to.session.stopped || to.room != nil {
		from.showError("That player is unavailable for an invitation")
		return
	}
	for _, existing := range h.invites {
		if existing.from == from && existing.to == to {
			from.showError("An invitation is already waiting for that player")
			return
		}
	}
	h.nextInvite++
	invite := &onlineInvite{id: fmt.Sprintf("invite-%d", h.nextInvite), from: from, to: to}
	h.invites[invite.id] = invite
	invite.timer = time.AfterFunc(inviteLifetime, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.invites[invite.id] == invite {
			h.closeInvite(invite)
		}
	})
	to.send(invite.message())
	from.send(protocol.Message{Action: "status", Target: to.id, Text: "Invitation sent to " + to.name})
}

func (h *onlineHub) answerInvite(to *onlinePlayer, id string, accept bool) {
	invite := h.invites[id]
	if invite == nil || invite.to != to {
		to.showError("That invitation has expired")
		return
	}
	from := invite.from
	if !accept {
		h.closeInvite(invite)
		from.send(protocol.Message{Action: "status", Target: to.id, Text: to.name + " declined the invitation"})
		return
	}
	if from.session == nil || from.session.stopped || to.room != nil {
		to.showError("That invitation is temporarily unavailable")
		return
	}
	room := from.room
	if room == nil {
		room = h.createRoom(from, time.Now())
	}
	room.members[to.id] = to
	to.room = room
	for _, other := range h.invites {
		if other.from == to || other.to == to || other.to == from {
			h.closeInvite(other)
		}
	}
	h.broadcastRoomSnapshot(room)
	for _, message := range room.chat {
		to.send(message)
	}
	h.broadcastPresence()
}

func (h *onlineHub) closeInvite(invite *onlineInvite) {
	delete(h.invites, invite.id)
	invite.timer.Stop()
	invite.to.send(protocol.Message{Action: "invite_closed", InviteID: invite.id})
}

func (i *onlineInvite) message() protocol.Message {
	return protocol.Message{Action: "invite", ID: i.from.id, Name: i.from.name, InviteID: i.id}
}
