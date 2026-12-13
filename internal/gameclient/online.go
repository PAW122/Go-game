package gameclient

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

const (
	onlineHeartbeat     = 2 * time.Second
	onlineReadLimit     = 12 * time.Second
	initialRetry        = 250 * time.Millisecond
	maxRetry            = 8 * time.Second
	maxBlend            = 100 * time.Millisecond
	maxAttackEvents     = 32
	maxProjectileEvents = 128
	attackRetention     = 500 * time.Millisecond
)

type OnlineAddress struct {
	Host     string
	Port     int
	Password string
	TLS      bool
}

type onlineVersionMismatch int

func (version onlineVersionMismatch) Error() string {
	switch {
	case version <= 0:
		return "Server has no protocol version. Update the server."
	case int(version) < protocol.OnlineVersion:
		return fmt.Sprintf("Server uses protocol %d. Update it to %d.", version, protocol.OnlineVersion)
	case int(version) > protocol.OnlineVersion:
		return fmt.Sprintf("Server uses protocol %d. Update the client from %d.", version, protocol.OnlineVersion)
	default:
		return "Server rejected the game version. Use matching builds."
	}
}

type OnlineSnapshot struct {
	ID, Name, Room, Host, World string
	Online, RoomReady           bool
	VersionMismatch             bool
	Status, CommandError        string
	CommandErrorVersion         uint64
	MusicEpoch, ServerNow       int64
	DungeonClock                protocol.DungeonClock
	RTT                         time.Duration
	Self                        protocol.PlayerState
	DungeonCorrection           protocol.PlayerState
	Players                     []protocol.PlayerState
	Presence, RoomMembers       []protocol.Presence
	Invites                     []protocol.Message
	Chat                        map[string]protocol.Message
	Dungeon                     *protocol.DungeonFloor
	Combat                      *protocol.DungeonCombat
	Discoveries                 protocol.DungeonDiscoveries
	EnemyPositions              []protocol.DungeonEnemyState // Positions blended for rendering.
	Attacks                     []protocol.DungeonAttack
	WeaponActions               map[string]DungeonWeaponAction
	Projectiles                 []protocol.DungeonProjectile
	Impacts                     []protocol.DungeonImpact
}

// Online maintains a resumable connection and publishes copies of its state.
type Online struct {
	cancel context.CancelFunc
	done   chan struct{}

	mu              sync.Mutex
	state           OnlineSnapshot
	connection      *websocket.Conn
	closing         bool
	commands        chan protocol.Message
	position        protocol.Message
	positionVersion uint64
	hasPosition     bool
	roomKnown       bool
	roomReceived    bool
	tracks          map[string]positionTrack
	enemyBlends     []positionBlend
	coinBlends      map[uint32]positionBlend
	invites         map[string]protocol.Message
	clockLocal      time.Time
	clockServer     time.Time
}

type positionTrack struct {
	positionBlend
	target protocol.PlayerState
}

type positionBlend struct {
	fromX, fromY float32
	updated      time.Time
	duration     time.Duration
}

type onlineUpdate struct {
	message  protocol.Message
	received time.Time
}

// StartOnline starts the background session. Network errors are reported in Snapshot.
func StartOnline(ctx context.Context, address OnlineAddress, name string) *Online {
	ctx, cancel := context.WithCancel(ctx)
	session := &Online{
		cancel:  cancel,
		done:    make(chan struct{}),
		state:   OnlineSnapshot{Name: name, Status: "Connecting..."},
		tracks:  make(map[string]positionTrack),
		invites: make(map[string]protocol.Message),
	}
	go session.run(ctx, address, name)
	return session
}

// Snapshot returns the latest roster, room state and interpolated positions.
func (o *Online) Snapshot() OnlineSnapshot {
	o.mu.Lock()
	defer o.mu.Unlock()
	now := time.Now()
	snapshot := o.state
	snapshot.RoomReady = o.state.Online && o.roomReceived
	snapshot.Discoveries.Enemies = slices.Clone(o.state.Discoveries.Enemies)
	snapshot.Discoveries.Items = slices.Clone(o.state.Discoveries.Items)
	if o.state.Dungeon != nil {
		floor := *o.state.Dungeon
		floor.Enemies = slices.Clone(floor.Enemies)
		floor.Rooms = slices.Clone(floor.Rooms)
		floor.Crates = slices.Clone(floor.Crates)
		floor.Doors = slices.Clone(floor.Doors)
		floor.Features = slices.Clone(floor.Features)
		floor.Obstacles = slices.Clone(floor.Obstacles)
		snapshot.Dungeon = &floor
	}
	snapshot.ServerNow = now.UnixMilli()
	if !o.clockLocal.IsZero() {
		snapshot.ServerNow = o.clockServer.Add(now.Sub(o.clockLocal)).UnixMilli()
	}
	if o.state.Combat != nil {
		combat := *o.state.Combat
		combat.EnemyHP = slices.Clone(combat.EnemyHP)
		combat.EnemyPositions = slices.Clone(combat.EnemyPositions)
		combat.CoinDrops = slices.Clone(combat.CoinDrops)
		combat.ItemDrops = slices.Clone(combat.ItemDrops)
		combat.PlayerHits = slices.Clone(combat.PlayerHits)
		combat.Spells = slices.Clone(combat.Spells)
		for i := range combat.Spells {
			combat.Spells[i].Targets = slices.Clone(combat.Spells[i].Targets)
		}
		for i := range combat.CoinDrops {
			coin := &combat.CoinDrops[i]
			coin.X, coin.Y = o.coinBlends[coin.ID].coordinatesAt(coin.X, coin.Y, now)
		}
		combat.CrateHP = slices.Clone(combat.CrateHP)
		combat.ClosedRooms = slices.Clone(combat.ClosedRooms)
		combat.RoomWaves = slices.Clone(combat.RoomWaves)
		combat.EnemyPaths = slices.Clone(combat.EnemyPaths)
		for index, path := range combat.EnemyPaths {
			combat.EnemyPaths[index] = slices.Clone(path)
		}
		snapshot.Combat = &combat
		snapshot.EnemyPositions = o.displayDungeonEnemies(combat.EnemyPositions, now)
	}
	dungeonNow := snapshot.DungeonClock.Time(snapshot.ServerNow)
	cutoff := dungeonNow - attackRetention.Milliseconds()
	maps.DeleteFunc(o.state.WeaponActions, func(_ string, action DungeonWeaponAction) bool {
		return action.At < cutoff
	})
	snapshot.WeaponActions = maps.Clone(o.state.WeaponActions)
	o.state.Attacks = slices.DeleteFunc(o.state.Attacks, func(attack protocol.DungeonAttack) bool {
		return attack.ServerTime < cutoff
	})
	snapshot.Attacks = slices.Clone(o.state.Attacks)
	for index := range snapshot.Attacks {
		snapshot.Attacks[index].Sweep = slices.Clone(snapshot.Attacks[index].Sweep)
	}
	o.state.Projectiles = slices.DeleteFunc(o.state.Projectiles, func(projectile protocol.DungeonProjectile) bool {
		return dungeonNow-projectile.ServerTime >= projectile.FlightMillis
	})
	snapshot.Projectiles = slices.Clone(o.state.Projectiles)
	o.state.Impacts = slices.DeleteFunc(o.state.Impacts, func(impact protocol.DungeonImpact) bool {
		return impact.ServerTime < cutoff
	})
	snapshot.Impacts = slices.Clone(o.state.Impacts)
	snapshot.Presence = append([]protocol.Presence(nil), o.state.Presence...)
	snapshot.RoomMembers = append([]protocol.Presence(nil), o.state.RoomMembers...)
	for _, track := range o.tracks {
		snapshot.Players = append(snapshot.Players, track.at(now))
	}
	for _, invitation := range o.invites {
		snapshot.Invites = append(snapshot.Invites, invitation)
	}
	sort.Slice(snapshot.Invites, func(i, j int) bool {
		return snapshot.Invites[i].InviteID < snapshot.Invites[j].InviteID
	})
	if len(o.state.Chat) > 0 {
		snapshot.Chat = make(map[string]protocol.Message, len(o.state.Chat))
		for id, message := range o.state.Chat {
			snapshot.Chat[id] = message
		}
	}
	return snapshot
}

// SendPosition replaces the pending location even while the server is offline.
func (o *Online) SendPosition(position protocol.Message) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if (position.Room != "" && position.Room != o.state.Room) ||
		(o.state.World != "" && position.World != o.state.World) {
		return
	}
	o.position = position
	o.positionVersion++
	o.hasPosition = true
}

func (o *Online) Invite(playerID string) bool {
	return playerID != "" && o.queue(protocol.Message{Action: "invite", Target: playerID})
}

func (o *Online) Accept(inviteID string) bool {
	return inviteID != "" && o.queue(protocol.Message{Action: "accept", InviteID: inviteID})
}

func (o *Online) Decline(inviteID string) bool {
	return inviteID != "" && o.queue(protocol.Message{Action: "decline", InviteID: inviteID})
}

func (o *Online) Leave() bool {
	return o.queue(protocol.Message{Action: "leave"})
}

func (o *Online) SetWorld(world string) bool {
	if world != protocol.WorldLobby && world != protocol.WorldPractice {
		return false
	}
	return o.queue(protocol.Message{Action: "world", World: world})
}

// EnterDungeon requests a server-generated floor for the current lobby or solo player.
func (o *Online) EnterDungeon() bool {
	return o.queue(protocol.Message{Action: "dungeon_enter"})
}

// NextDungeon asks the server to advance the current dungeon room.
func (o *Online) NextDungeon() bool {
	return o.queue(protocol.Message{Action: "dungeon_next"})
}

func (o *Online) SetDungeonPaused(paused bool) bool {
	return o.queue(protocol.Message{Action: protocol.ActionDungeonPause, Paused: paused})
}

func (o *Online) OpenDungeonChest() bool {
	return o.queue(protocol.Message{Action: protocol.ActionDungeonOpenChest})
}

func (o *Online) PickupDungeonItem(dropID uint64, slot int) bool {
	if dropID == 0 || slot < 0 || slot >= len(protocol.DungeonLoadout()) {
		return false
	}
	return o.queue(protocol.Message{Action: protocol.ActionDungeonPickup, DropID: dropID, HotbarSlot: slot})
}

func (o *Online) BuyDungeonItem(item protocol.ItemKind) bool {
	if protocol.DungeonShopPrice(item) == 0 {
		return false
	}
	return o.queue(protocol.Message{Action: protocol.ActionDungeonBuy, Item: item})
}

// BeginDungeonBowDraw lets the server start timing the current bow draw.
func (o *Online) BeginDungeonBowDraw() bool {
	return o.queue(protocol.Message{Action: protocol.ActionDungeonBowDraw})
}

// CancelDungeonBowDraw abandons the current draw without releasing an arrow.
func (o *Online) CancelDungeonBowDraw() bool {
	return o.queue(protocol.Message{Action: protocol.ActionDungeonBowCancel})
}

// UseDungeonItem aims a weapon in world coordinates or consumes a healing potion.
// Using the bow releases the current draw.
func (o *Online) UseDungeonItem(item protocol.ItemKind, x, y float32) bool {
	if item == protocol.ItemHealingPotion {
		x, y = 0, 0
	} else if _, ok := protocol.Weapon(item); !ok ||
		math.IsNaN(float64(x)) || math.IsNaN(float64(y)) ||
		math.IsInf(float64(x), 0) || math.IsInf(float64(y), 0) {
		return false
	}
	return o.queue(protocol.Message{Action: protocol.ActionDungeonUse, Item: item, X: x, Y: y})
}

func (o *Online) Chat(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > protocol.MaxChatRunes {
		return false
	}
	return o.queue(protocol.Message{Action: "chat", Text: text})
}

func (o *Online) queue(message protocol.Message) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	switch message.Action {
	case "chat", "world", "leave":
		if !o.roomReceived || o.state.Room == "" {
			return false
		}
		message.Room = o.state.Room
	case "dungeon_enter":
		if !o.roomReceived || (o.state.Room != "" && o.state.World != protocol.WorldLobby) {
			return false
		}
		message.Room, message.World = o.state.Room, o.state.World
	case "dungeon_next", protocol.ActionDungeonPause:
		if !o.roomReceived || o.state.Room == "" || o.state.Dungeon == nil {
			return false
		}
		message.Room, message.World = o.state.Room, o.state.World
	case protocol.ActionDungeonUse, protocol.ActionDungeonOpenChest, protocol.ActionDungeonBuy, protocol.ActionDungeonPickup,
		protocol.ActionDungeonBowDraw, protocol.ActionDungeonBowCancel:
		if !o.roomReceived || o.state.Combat == nil || o.state.Combat.Vitals.HP == 0 ||
			(!o.hasPosition && message.Action != protocol.ActionDungeonBowDraw && message.Action != protocol.ActionDungeonBowCancel) {
			return false
		}
		message.Room, message.World = o.state.Room, o.state.World
	}
	select {
	case o.commands <- message:
		return true
	default:
		return false
	}
}

func (o *Online) Close() {
	o.mu.Lock()
	if o.closing {
		o.mu.Unlock()
		<-o.done
		return
	}
	o.closing = true
	conn := o.connection
	o.commands = nil
	o.mu.Unlock()
	if conn != nil {
		_ = conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(250*time.Millisecond))
	}
	o.cancel()
	<-o.done
}

func (o *Online) run(ctx context.Context, address OnlineAddress, name string) {
	defer close(o.done)
	status := "Offline."
	incompatible := false
	defer func() { o.disconnected(status, false, incompatible) }()

	var sequence uint64
	var token string
	delay := initialRetry
	for ctx.Err() == nil {
		conn, assignment, helloRTT, err := connectOnline(ctx, address, name, token)
		if err == nil {
			token = assignment.Token
			connectedAt := time.Now()
			err = o.runConnection(ctx, conn, assignment, helloRTT, &sequence)
			if time.Since(connectedAt) >= onlineReadLimit {
				delay = initialRetry
			}
		}
		if ctx.Err() != nil {
			return
		}
		var mismatch onlineVersionMismatch
		if errors.As(err, &mismatch) {
			incompatible = true
			status = mismatch.Error()
			return
		}
		o.disconnected("Reconnecting. "+err.Error(), true, false)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		delay = min(2*delay, maxRetry)
	}
}

func (o *Online) disconnected(status string, retry, versionMismatch bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.state.Online = false
	o.state.Status = status
	o.state.VersionMismatch = versionMismatch
	o.state.Presence = nil
	o.state.RoomMembers = nil
	o.state.Chat = nil
	o.state.RTT = 0
	o.state.Self = protocol.PlayerState{}
	o.state.DungeonCorrection = protocol.PlayerState{}
	o.clearDungeonEffects()
	o.enemyBlends = nil
	o.coinBlends = nil
	o.connection = nil
	o.commands = nil
	o.roomReceived = false
	clear(o.tracks)
	clear(o.invites)
	if !retry {
		o.state.Room, o.state.Host, o.state.World = "", "", ""
		o.state.MusicEpoch = 0
		o.state.DungeonClock = protocol.DungeonClock{}
		o.state.Dungeon = nil
		o.state.Combat = nil
	}
}

func (o *Online) runConnection(ctx context.Context, conn *websocket.Conn, assignment protocol.Message, helloRTT time.Duration, sequence *uint64) error {
	ctx, cancel := context.WithCancel(ctx)
	stopClosing := context.AfterFunc(ctx, func() { _ = conn.Close() })
	updates := make(chan onlineUpdate, 32)
	readError := make(chan error, 1)
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		readError <- readOnline(ctx, conn, updates)
	}()
	defer func() {
		cancel()
		stopClosing()
		_ = conn.Close()
		<-readerDone
	}()

	commands := make(chan protocol.Message, 32)
	o.mu.Lock()
	if o.closing {
		o.mu.Unlock()
		return context.Canceled
	}
	o.state.ID, o.state.Name = assignment.ID, assignment.Name
	o.mergeDungeonDiscoveries(assignment.Discoveries)
	o.state.Online = true
	o.state.Status = "Connected."
	o.commands = commands
	o.connection = conn
	o.updateClock(assignment.ServerTime, helloRTT, time.Now(), true)
	o.mu.Unlock()

	positions := time.NewTicker(positionInterval)
	defer positions.Stop()
	heartbeats := time.NewTicker(onlineHeartbeat)
	defer heartbeats.Stop()
	pingAt, err := pingOnline(conn)
	if err != nil {
		return err
	}
	pendingPings := map[int64]time.Time{pingAt.UnixMilli(): pingAt}

	var sentVersion uint64
	var lastPositionSent time.Time
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-readError:
			return err
		case update := <-updates:
			var sentAt time.Time
			if update.message.Action == "heartbeat" {
				sentAt = pendingPings[update.message.ClientTime]
				delete(pendingPings, update.message.ClientTime)
			}
			o.receive(update.message, update.received, sentAt)
		case message := <-commands:
			if err := writeOnline(conn, message); err != nil {
				return err
			}
		case <-heartbeats.C:
			pingAt, err = pingOnline(conn)
			if err != nil {
				return err
			}
			for timestamp, sentAt := range pendingPings {
				if pingAt.Sub(sentAt) > onlineReadLimit {
					delete(pendingPings, timestamp)
				}
			}
			pendingPings[pingAt.UnixMilli()] = pingAt
		case <-positions.C:
			refresh := time.Since(lastPositionSent) >= positionRefreshInterval
			message, version, ok := o.nextPosition(sentVersion, refresh)
			if !ok {
				continue
			}
			*sequence = *sequence + 1
			message.Seq = *sequence
			if err := writeOnline(conn, message); err != nil {
				return err
			}
			sentVersion, lastPositionSent = version, time.Now()
		}
	}
}

func (o *Online) nextPosition(sent uint64, refresh bool) (protocol.Message, uint64, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	position := o.position
	if !o.roomReceived || o.state.Room == "" || !o.hasPosition || position.World != o.state.World ||
		(position.Room != "" && position.Room != o.state.Room) ||
		(o.positionVersion == sent && !refresh) {
		return protocol.Message{}, 0, false
	}
	position.Action = "loop"
	position.Room = o.state.Room
	position.ControlSum = protocol.PositionChecksum(position.X, position.Y)
	return position, o.positionVersion, true
}

func (o *Online) receive(message protocol.Message, now, pingAt time.Time) {
	o.mu.Lock()
	defer o.mu.Unlock()
	switch message.Action {
	case "presence":
		o.state.Presence = message.Players
	case "room":
		o.updateRoom(message, now)
	case protocol.ActionDungeonPause:
		if o.currentDungeon(message.Room, message.World) && message.DungeonClock != nil {
			o.state.DungeonClock = *message.DungeonClock
			if message.DungeonClock.PausedAt != 0 {
				o.enemyBlends, o.coinBlends = nil, nil
			}
		}
	case protocol.ActionDungeonCombat:
		if o.currentDungeon(message.Room, message.World) && message.Combat.Valid(o.state.Dungeon) {
			o.updateDungeonCombat(message.Combat, now, false)
			o.mergeDungeonDiscoveries(message.Discoveries)
		}
	case protocol.ActionDungeonAttack:
		if o.currentDungeon(message.Room, message.World) && message.ServerTime > 0 && message.Attack.Valid(o.state.Dungeon) {
			attack := *message.Attack
			attack.ServerTime = message.ServerTime
			o.state.Attacks = appendCombatEvent(o.state.Attacks, attack, maxAttackEvents)
			o.recordDungeonWeaponAction(message.ID, attack.Item, attack.ServerTime, attack.FromX, attack.FromY, attack.ToX, attack.ToY)
		}
	case protocol.ActionDungeonProjectile:
		if o.currentDungeon(message.Room, message.World) && message.ServerTime > 0 && message.Projectile.Valid(o.state.Dungeon) {
			projectile := *message.Projectile
			projectile.ServerTime = message.ServerTime
			o.startProjectile(projectile)
			if !projectile.Hostile {
				o.recordDungeonWeaponAction(message.ID, projectile.Item, projectile.ServerTime,
					projectile.FromX, projectile.FromY, projectile.ToX, projectile.ToY)
			}
		}
	case protocol.ActionDungeonImpact:
		if o.currentDungeon(message.Room, message.World) && message.ServerTime > 0 && message.Impact.Valid(o.state.Dungeon) {
			impact := *message.Impact
			impact.ServerTime = message.ServerTime
			o.finishProjectile(impact)
		}
	case protocol.ActionDungeonPositionCorrected:
		o.updateDungeonPositionCorrection(message)
	case "loop", "sync":
		if o.roomReceived && message.Room == o.state.Room && message.World == o.state.World {
			o.updatePosition(protocol.PlayerState{
				ID: message.ID, World: message.World, X: message.X, Y: message.Y,
				Direction: message.Direction, PlayerFrame: message.PlayerFrame,
				PlayerSrcX: message.PlayerSrcX, PlayerSrcY: message.PlayerSrcY,
				Seq: message.Seq, ServerTime: message.ServerTime,
				Moving: message.Moving, Ghost: message.Ghost, AnimationStart: message.AnimationStart,
			}, now)
		}
	case "animation":
		if o.roomReceived && message.ID == o.state.ID && message.Room == o.state.Room &&
			message.World == o.state.World && message.Seq >= o.state.Self.Seq {
			phase := &o.state.Self
			phase.ID, phase.World, phase.Direction = message.ID, message.World, message.Direction
			phase.Moving, phase.AnimationStart, phase.ServerTime = message.Moving, message.AnimationStart, message.ServerTime
			phase.Seq = message.Seq
		}
	case "player_left":
		delete(o.tracks, message.ID)
		delete(o.state.Chat, message.ID)
	case "invite":
		if message.InviteID != "" {
			message.Players, message.States, message.Dungeon = nil, nil, nil
			message.Combat, message.Attack = nil, nil
			message.Projectile, message.Impact = nil, nil
			o.invites[message.InviteID] = message
		}
	case "invite_closed":
		delete(o.invites, message.InviteID)
	case "status", "error":
		if message.Text != "" {
			o.state.Status = message.Text
			if message.Action == "error" {
				o.state.CommandError = message.Text
				o.state.CommandErrorVersion++
			}
		}
	case "chat":
		if o.roomReceived && message.Room == o.state.Room && message.World == o.state.World && message.ID != "" {
			if o.state.Chat == nil {
				o.state.Chat = make(map[string]protocol.Message)
			}
			message.Players, message.States, message.Dungeon = nil, nil, nil
			message.Combat, message.Attack = nil, nil
			message.Projectile, message.Impact = nil, nil
			o.state.Chat[message.ID] = message
		}
	case "heartbeat":
		if !pingAt.IsZero() && message.ClientTime == pingAt.UnixMilli() && message.ServerTime > 0 && !now.Before(pingAt) {
			rtt := now.Sub(pingAt)
			o.state.RTT = rtt
			o.updateClock(message.ServerTime, rtt, now, false)
		}
	}
}

func (o *Online) currentDungeon(room, world string) bool {
	return o.roomReceived && o.state.Dungeon != nil && room == o.state.Room && world == o.state.World
}

func (o *Online) updateDungeonPositionCorrection(message protocol.Message) {
	if !o.currentDungeon(message.Room, message.World) || message.ID == "" || message.ID != o.state.ID ||
		message.Seq <= o.state.DungeonCorrection.Seq || message.Seq < o.state.Self.Seq {
		return
	}
	floor := o.state.Dungeon
	if !(message.X >= 0 && message.X < float32(floor.Width*protocol.TileSize) &&
		message.Y >= 0 && message.Y < float32(floor.Height*protocol.TileSize)) ||
		!floor.Walkable(protocol.Tile{Column: int(message.X / protocol.TileSize), Row: int(message.Y / protocol.TileSize)}) {
		return
	}
	o.state.DungeonCorrection = protocol.PlayerState{
		ID: message.ID, World: message.World, X: message.X, Y: message.Y,
		Seq: message.Seq, ServerTime: message.ServerTime,
	}
}

func (o *Online) clearDungeonEffects() {
	o.state.Attacks, o.state.Projectiles, o.state.Impacts = nil, nil, nil
	o.state.WeaponActions = nil
}

func (o *Online) mergeDungeonDiscoveries(discoveries *protocol.DungeonDiscoveries) {
	if discoveries.Valid() {
		o.state.Discoveries.Merge(*discoveries)
	}
}

func (o *Online) updateRoom(message protocol.Message, now time.Time) {
	var floor *protocol.DungeonFloor
	switch message.World {
	case "", protocol.WorldLobby, protocol.WorldPractice:
	default:
		if message.Room == "" || message.Dungeon == nil || !message.Dungeon.Valid() ||
			message.World != protocol.DungeonWorld(message.Dungeon.Level) {
			o.state.Status = "The server sent an invalid dungeon map."
			o.state.CommandError = o.state.Status
			o.state.CommandErrorVersion++
			return
		}
		level := *message.Dungeon
		floor = &level
	}
	changed := o.state.Room != message.Room || o.state.World != message.World ||
		(floor != nil && o.state.Dungeon != nil && floor.Seed != o.state.Dungeon.Seed)
	if changed {
		if o.roomKnown {
			o.hasPosition = false
		}
		o.state.Chat = nil
		o.state.Self = protocol.PlayerState{}
		o.state.DungeonCorrection = protocol.PlayerState{}
		o.clearDungeonEffects()
		clear(o.tracks)
	}
	if message.Combat.Valid(floor) {
		o.updateDungeonCombat(message.Combat, now, changed || !o.roomReceived)
	} else if changed || floor == nil || !o.roomReceived {
		o.state.Combat = nil
		o.enemyBlends = nil
		o.coinBlends = nil
	}
	o.roomKnown = true
	o.roomReceived = true
	o.state.Room, o.state.Host, o.state.World = message.Room, message.Host, message.World
	o.state.Dungeon = floor
	o.state.DungeonClock = protocol.DungeonClock{}
	if floor != nil && message.DungeonClock != nil {
		o.state.DungeonClock = *message.DungeonClock
	}
	o.state.MusicEpoch = message.MusicEpoch
	o.state.RoomMembers = message.Players
	o.mergeDungeonDiscoveries(message.Discoveries)

	active := make(map[string]bool, len(message.States))
	for _, state := range message.States {
		if state.World == o.state.World {
			if state.ID == o.state.ID {
				if state.Seq >= o.state.Self.Seq {
					o.state.Self = state
				}
				continue
			}
			o.updatePosition(state, now)
			active[state.ID] = true
		}
	}
	for id := range o.tracks {
		if !active[id] {
			delete(o.tracks, id)
			delete(o.state.Chat, id)
		}
	}
}

func (o *Online) updatePosition(state protocol.PlayerState, now time.Time) {
	if state.ID == "" || state.ID == o.state.ID {
		return
	}
	previous, found := o.tracks[state.ID]
	if found && state.Seq <= previous.target.Seq {
		return
	}
	track := positionTrack{positionBlend: positionBlend{updated: now}, target: state}
	if found && previous.target.World == state.World {
		current := previous.at(now)
		dx, dy := state.X-current.X, state.Y-current.Y
		if dx*dx+dy*dy <= 96*96 {
			track.fromX, track.fromY = current.X, current.Y
			track.duration = min(max(now.Sub(previous.updated), positionInterval), maxBlend)
		}
	}
	o.tracks[state.ID] = track
}

func (track positionTrack) at(now time.Time) protocol.PlayerState {
	state := track.target
	state.X, state.Y = track.coordinatesAt(state.X, state.Y, now)
	return state
}

func (blend positionBlend) coordinatesAt(x, y float32, now time.Time) (float32, float32) {
	elapsed := now.Sub(blend.updated)
	if blend.duration > 0 && elapsed < blend.duration {
		fraction := float32(max(elapsed, 0)) / float32(blend.duration)
		x = blend.fromX + (x-blend.fromX)*fraction
		y = blend.fromY + (y-blend.fromY)*fraction
	}
	return x, y
}

func (o *Online) updateClock(milliseconds int64, rtt time.Duration, now time.Time, reset bool) {
	if milliseconds <= 0 {
		return
	}
	sample := time.UnixMilli(milliseconds).Add(rtt / 2)
	if !reset && !o.clockLocal.IsZero() {
		predicted := o.clockServer.Add(now.Sub(o.clockLocal))
		sample = predicted.Add(sample.Sub(predicted) / 4)
	}
	o.clockLocal, o.clockServer = now, sample
}

func connectOnline(ctx context.Context, address OnlineAddress, name, token string) (*websocket.Conn, protocol.Message, time.Duration, error) {
	host := strings.TrimSpace(address.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if address.Port < 1 || address.Port > 65535 {
		return nil, protocol.Message{}, 0, errors.New("online server port must be between 1 and 65535")
	}
	endpoint := url.URL{Scheme: "ws", Host: net.JoinHostPort(host, strconv.Itoa(address.Port)), Path: "/online"}
	if address.TLS {
		endpoint.Scheme = "wss"
	}
	request := http.Request{Header: make(http.Header)}
	if address.Password != "" {
		request.SetBasicAuth("", address.Password)
	}
	dialer := websocket.Dialer{HandshakeTimeout: connectTimeout, NetDialContext: dialLocalOnline}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	conn, response, err := dialer.DialContext(ctx, endpoint.String(), request.Header)
	if err != nil {
		if response != nil {
			_ = response.Body.Close()
			err = fmt.Errorf("online server returned HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode))
		}
		return nil, protocol.Message{}, 0, err
	}

	stopClosing := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopClosing()
	conn.SetReadLimit(256 * 1024)
	deadline, _ := ctx.Deadline()
	sentAt := time.Now()
	if err := conn.SetReadDeadline(deadline); err != nil {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, err
	}
	if err := writeOnline(conn, protocol.Message{Action: "hello", Name: name, Token: token, Version: protocol.OnlineVersion}); err != nil {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, err
	}
	var assignment protocol.Message
	if err := conn.ReadJSON(&assignment); err != nil {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, fmt.Errorf("read online session: %w", err)
	}
	if assignment.Action == protocol.ActionVersionMismatch ||
		(assignment.Action == "set_id" && assignment.Version != protocol.OnlineVersion) {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, onlineVersionMismatch(assignment.Version)
	}
	if assignment.Action != "set_id" || assignment.ID == "" || assignment.Token == "" {
		_ = conn.Close()
		if assignment.Action == "error" && assignment.Text != "" {
			return nil, protocol.Message{}, 0, errors.New(assignment.Text)
		}
		return nil, protocol.Message{}, 0, errors.New("online server did not assign a session")
	}
	if !stopClosing() {
		_ = conn.Close()
		return nil, protocol.Message{}, 0, ctx.Err()
	}
	return conn, assignment, time.Since(sentAt), nil
}

// Resolve once and connect to the vetted address itself, including for DNS names.
func dialLocalOnline(ctx context.Context, network, endpoint string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		return nil, err
	}
	address, err := netip.ParseAddr(host)
	addresses := []netip.Addr{address}
	if err != nil {
		addresses, err = net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
	}
	var dialError error
	dialer := net.Dialer{Timeout: time.Second}
	for _, address := range addresses {
		address = address.Unmap()
		if !address.IsLoopback() && !address.IsPrivate() {
			continue
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
		if err == nil {
			return conn, nil
		}
		dialError = err
	}
	if dialError != nil {
		return nil, dialError
	}
	return nil, errors.New("online server must use a loopback or private address")
}

func readOnline(ctx context.Context, conn *websocket.Conn, updates chan<- onlineUpdate) error {
	for {
		if err := conn.SetReadDeadline(time.Now().Add(onlineReadLimit)); err != nil {
			return err
		}
		var message protocol.Message
		if err := conn.ReadJSON(&message); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case updates <- onlineUpdate{message: message, received: time.Now()}:
		}
	}
}

func pingOnline(conn *websocket.Conn) (time.Time, error) {
	at := time.Now()
	err := writeOnline(conn, protocol.Message{Action: "heartbeat", ClientTime: at.UnixMilli()})
	return at, err
}

func writeOnline(conn *websocket.Conn, message protocol.Message) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return conn.WriteJSON(message)
}
