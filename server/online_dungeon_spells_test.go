package server

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonHealerRestoresOnlyWoundedAlliesInItsRoom(t *testing.T) {
	room, player := dungeonSpellTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemyHealer, Tile: protocol.Tile{Column: 8, Row: 5}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 9, Row: 5}},
		{Kind: protocol.EnemyArcher, Tile: protocol.Tile{Column: 10, Row: 6}},
		{Kind: protocol.EnemySlime, Tile: protocol.Tile{Column: 3, Row: 2}},
		{Kind: protocol.EnemySlime, Tile: protocol.Tile{Column: 8, Row: 6}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 13, Row: 5}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 8, Row: 4}},
	})
	room.dungeon.Level = 3
	room.setDungeonCombat(room.dungeon)
	hub := &onlineHub{}
	now := time.Unix(1000, 0)
	maxSkeleton := room.dungeon.EnemyMaxHP(protocol.EnemySkeleton)
	maxArcher := room.dungeon.EnemyMaxHP(protocol.EnemyArcher)
	hp := room.combat.enemyHP
	hp[0]--
	hp[1], hp[2], hp[3], hp[4], hp[5] = maxSkeleton-5, maxArcher-15, 5, 0, 10

	setAITestPlayerTile(player, protocol.Tile{Column: 2, Row: 5})
	if hub.advanceDungeonSpells(room, now) || len(room.combat.magic.snapshot()) != 0 {
		t.Fatal("the healer cast while the player was still at the threshold")
	}
	setAITestPlayerTile(player, protocol.Tile{Column: 5, Row: 5})
	// Cover shields the healer from the player, while both wounded allies stay in range.
	floor := room.dungeon
	wall := 5*floor.Width + 6
	floor.Tiles = floor.Tiles[:wall] + "#" + floor.Tiles[wall+1:]
	if !hub.advanceDungeonSpells(room, now) || !slices.Equal(hp[1:], []int{maxSkeleton, maxArcher - 1, 5, 0, 10, maxSkeleton}) {
		t.Fatalf("the healer did not heal only living nearby allies in its room: %v", hp)
	}
	spells := room.combat.magic.snapshot()
	if len(spells) != 1 || spells[0].Kind != protocol.SpellHeal || spells[0].At != now.UnixMilli() ||
		!slices.Equal(spells[0].Targets, []int{1, 2}) {
		t.Fatalf("expected a healing pulse with only the allies whose HP increased: %+v", spells)
	}
	spells[0].At++
	spells[0].Targets[0] = 4
	if saved := room.combat.magic.snapshot()[0]; saved.At != now.UnixMilli() || saved.Targets[0] != 1 {
		t.Fatal("a snapshot must not mutate active spell state")
	}
	if !hub.advanceDungeonSpells(room, now.Add(protocol.DungeonHealEffectMillis*time.Millisecond)) || len(room.combat.magic.snapshot()) != 0 {
		t.Fatal("the healing pulse remained after the effect finished")
	}
	if hub.advanceDungeonSpells(room, now.Add(dungeonHealCooldown-time.Millisecond)) || hp[2] != maxArcher-1 {
		t.Fatal("the healer cast during cooldown")
	}
	if !hub.advanceDungeonSpells(room, now.Add(dungeonHealCooldown)) || hp[2] != maxArcher {
		t.Fatal("the healer did not cast again after cooldown")
	}
	if next := room.combat.magic.snapshot(); len(next) != 1 || !slices.Equal(next[0].Targets, []int{2}) {
		t.Fatalf("the second heal did not record its sole wounded ally: %+v", next)
	}
}

func TestDungeonMeteorLocksItsLandingAndDamagesNearbyPlayersOnce(t *testing.T) {
	room, player := dungeonSpellTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemyMeteorMage, Tile: protocol.Tile{Column: 6, Row: 5}},
	})
	room.dungeon.Level = 3
	const expectedHP = protocol.MaxHP - 1
	now := time.Unix(1000, 0)
	landing := protocol.Tile{Column: 10, Row: 5}
	setAITestPlayerTile(player, landing)
	bystander := &onlinePlayer{id: "bystander", room: room, session: &onlineSession{}}
	outsider := &onlinePlayer{id: "outsider", room: room, session: &onlineSession{}}
	for _, other := range []*onlinePlayer{bystander, outsider} {
		other.combat.vitals = protocol.DefaultVitals()
		other.position.ID = other.id
		room.members[other.id] = other
	}
	setAITestPlayerTile(bystander, protocol.Tile{Column: 10, Row: 6})
	setAITestPlayerTile(outsider, protocol.Tile{Column: 12, Row: 5})
	hub := &onlineHub{}
	if !hub.advanceDungeonSpells(room, now) {
		t.Fatal("the mage did not mark a landing point")
	}
	impactAt := now.Add(protocol.DungeonMeteorWindup)
	point := combatTileCenter(landing)
	spell := protocol.DungeonSpell{Kind: protocol.SpellMeteor, X: float32(point.x), Y: float32(point.y), At: impactAt.UnixMilli()}
	if got := room.combat.magic.snapshot(); len(got) != 1 || !reflect.DeepEqual(got[0], spell) {
		t.Fatalf("meteor telegraphed the wrong landing point: %+v", got)
	}
	setAITestPlayerTile(player, protocol.Tile{Column: 6, Row: 2})
	if hub.advanceDungeonSpells(room, impactAt.Add(-time.Millisecond)) || bystander.combat.vitals != protocol.DefaultVitals() {
		t.Fatal("the meteor hit before its announced landing time")
	}
	if !hub.advanceDungeonSpells(room, impactAt) || bystander.combat.vitals.Armor != 0 || bystander.combat.vitals.HP != expectedHP ||
		player.combat.vitals != protocol.DefaultVitals() || outsider.combat.vitals != protocol.DefaultVitals() {
		t.Fatalf("meteor hit the wrong targets: %+v, %+v, %+v", player.combat.vitals, bystander.combat.vitals, outsider.combat.vitals)
	}
	if hub.advanceDungeonSpells(room, impactAt.Add(time.Millisecond)) || bystander.combat.vitals.HP != expectedHP {
		t.Fatal("the same meteor landed twice")
	}
	if !hub.advanceDungeonSpells(room, impactAt.Add(protocol.DungeonMeteorEffectMillis*time.Millisecond)) || len(room.combat.magic.snapshot()) != 0 {
		t.Fatal("the meteor remained after its explosion finished")
	}
}

func TestOnlineDungeonMeteorSynchronizesWarningAndImpact(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	lobby := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)
	fixture, _ := dungeonSpellTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemyMeteorMage, Tile: protocol.Tile{Column: 6, Row: 5}},
	})
	hub.mu.Lock()
	hub.switchRoomWorld(hub.players[identity.ID].room, protocol.DungeonWorld(1), fixture.dungeon)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)

	target := combatTileCenter(protocol.Tile{Column: 8, Row: 5})
	sendOnline(t, host, onlinePosition(lobby.Room, first.World, float32(target.x), float32(target.y), false))
	warning := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil &&
			len(message.Combat.Spells) != 0 && message.Combat.Spells[0].Kind == protocol.SpellMeteor
	}
	hostWarning := readOnlineUntil(t, host, warning)
	guestWarning := readOnlineUntil(t, guest, warning)
	spell := hostWarning.Combat.Spells[0]
	if !reflect.DeepEqual(spell, guestWarning.Combat.Spells[0]) || spell.At <= hostWarning.ServerTime ||
		spell.X != float32(target.x) || spell.Y != float32(target.y) || !hostWarning.Combat.Valid(first.Dungeon) {
		t.Fatalf("meteor warning did not synchronize: %+v vs %+v", hostWarning.Combat.Spells, guestWarning.Combat.Spells)
	}

	impact := func(message protocol.Message) bool {
		return warning(message) && message.ServerTime >= spell.At && reflect.DeepEqual(message.Combat.Spells[0], spell)
	}
	hostImpact := readOnlineUntil(t, host, impact)
	guestImpact := readOnlineUntil(t, guest, impact)
	if hostImpact.Combat.Vitals.Armor != protocol.MaxArmor-dungeonMeteorDamage ||
		hostImpact.Combat.Vitals.HP != protocol.MaxHP || guestImpact.Combat.Vitals != protocol.DefaultVitals() {
		t.Fatalf("unexpected vitals on impact: %+v vs %+v", hostImpact.Combat.Vitals, guestImpact.Combat.Vitals)
	}
}

func dungeonSpellTestRoom(enemies []protocol.EnemySpawn) (*onlineRoom, *onlinePlayer) {
	room, player := dungeonAITestRoom(nil)
	floor := room.dungeon
	floor.Width, floor.Height = 20, 11
	wall := strings.Repeat("#", floor.Width)
	open := "#" + strings.Repeat(".", floor.Width-2) + "#"
	floor.Tiles = wall + strings.Repeat(open, floor.Height-2) + wall
	floor.Enemies = enemies
	floor.Rooms = []protocol.DungeonRoom{
		{Column: 2, Row: 1, Width: 10, Height: 9},
		{Column: 12, Row: 1, Width: 7, Height: 9},
	}
	room.setDungeonCombat(floor)
	return room, player
}
