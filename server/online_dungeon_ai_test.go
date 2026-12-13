package server

import (
	"math"
	"strings"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonEnemyPursuesVisiblePlayerAndInvestigatesLastSeen(t *testing.T) {
	room, player := dungeonAITestRoom(nil)
	enemy := &room.combat.enemies[0]
	start := enemy.position
	hidden := protocol.Tile{Column: 9, Row: 3}
	setAITestPlayerTile(player, hidden)
	if room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position != start {
		t.Fatal("the enemy pursued a player behind a wall before seeing them")
	}

	seen := protocol.Tile{Column: 5, Row: 3}
	setAITestPlayerTile(player, seen)
	seenPosition := combatTileCenter(seen)
	if !room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position.x <= start.x ||
		!enemy.hasLastSeen || enemy.lastSeen != seenPosition || !enemy.moving {
		t.Fatalf("the enemy did not pursue the visible player: %+v", enemy)
	}
	setAITestPlayerTile(player, hidden)
	for range 15 {
		room.advanceDungeonEnemies(dungeonCombatInterval)
	}
	if enemy.position != seenPosition || enemy.hasLastSeen || enemy.moving {
		t.Fatalf("the enemy did not stop at the location last seen: %+v", enemy)
	}
	if room.advanceDungeonEnemies(dungeonCombatInterval) {
		t.Fatal("the enemy kept moving toward the player's hidden position")
	}
}

func TestDungeonEnemyRoutesToItsLastSeenTileWithoutCrossingWalls(t *testing.T) {
	room, _ := dungeonAITestRoom(nil)
	enemy := &room.combat.enemies[0]
	seen := protocol.Tile{Column: 9, Row: 3}
	enemy.lastSeen, enemy.hasLastSeen = combatTileCenter(seen), true

	for range 80 {
		previous := enemy.position
		room.advanceDungeonEnemies(dungeonCombatInterval)
		dx, dy := enemy.position.x-previous.x, enemy.position.y-previous.y
		if !room.dungeonWalkable(enemyTile(enemy.position)) ||
			!room.dungeonLineClear(previous, dx, dy, math.Hypot(dx, dy)) {
			t.Fatalf("the enemy passed through a wall between %+v and %+v", previous, enemy.position)
		}
	}
	if enemy.position != combatTileCenter(seen) || enemy.hasLastSeen || enemy.moving {
		t.Fatalf("the enemy did not reach its last-seen tile: %+v", enemy)
	}
}

func TestDungeonCrateBlocksEnemySightUntilDestroyed(t *testing.T) {
	crate := protocol.Tile{Column: 4, Row: 3}
	room, player := dungeonAITestRoom([]protocol.Tile{crate})
	setAITestPlayerTile(player, protocol.Tile{Column: 5, Row: 3})
	enemy := &room.combat.enemies[0]
	start := enemy.position
	if room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position != start {
		t.Fatal("the enemy saw the player through an intact crate")
	}
	room.damageCrate(0, protocol.CrateMaxHP)
	if !room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position.x <= start.x {
		t.Fatalf("the enemy did not see the player after crate destruction: %+v", enemy)
	}
}

func TestDungeonEnemyTracksThePlayerOnlyInsideItsRoom(t *testing.T) {
	room, player := dungeonRangedAITestRoom(protocol.EnemySkeleton, nil)
	room.dungeon.Level = 3
	room.dungeon.Rooms = []protocol.DungeonRoom{{Column: 2, Row: 1, Width: 8, Height: 6}}
	room.setDungeonCombat(room.dungeon)
	enemy := &room.combat.enemies[0]
	spawn := enemy.position
	for _, column := range []int{10, 9} {
		setAITestPlayerTile(player, protocol.Tile{Column: column, Row: 3})
		room.advanceDungeonEnemies(dungeonCombatInterval)
		if enemy.hasLastSeen || enemy.position != spawn {
			t.Fatalf("enemy reacted to a player at column %d before entering the room: %+v", column, enemy)
		}
	}
	entered := protocol.Tile{Column: 8, Row: 3}
	setAITestPlayerTile(player, entered)
	room.advanceDungeonEnemies(dungeonCombatInterval)
	if !enemy.hasLastSeen || !enemy.moving || enemy.lastSeen != combatTileCenter(entered) || enemy.position.x-spawn.x <= 6.9 {
		t.Fatalf("enemy did not pursue the player inside the room: %+v", enemy)
	}
	setAITestPlayerTile(player, protocol.Tile{Column: 9, Row: 3})
	room.advanceDungeonEnemies(dungeonCombatInterval)
	if enemy.lastSeen != combatTileCenter(entered) {
		t.Fatalf("enemy kept tracking the player outside the room: %+v", enemy)
	}

	enemy.position = combatTileCenter(entered)
	if room.dungeonEnemyCanStrike(0, combatTileCenter(protocol.Tile{Column: 9, Row: 3})) {
		t.Fatal("enemy could strike through the threshold")
	}
	setAITestPlayerTile(player, entered)
	now := time.Now()
	weapon, _ := protocol.EnemyMeleeWeapon(protocol.EnemySkeleton)
	room.advanceDungeonMelee(now)
	room.advanceDungeonMelee(now.Add(weapon.Windup))
	if damage := protocol.MaxArmor - player.combat.vitals.Armor; damage != 14 {
		t.Fatalf("enemy strike dealt %d damage inside the room on floor 3, want 14", damage)
	}
}

func TestDungeonArcherRequiresThePlayerToStayInsideItsRoom(t *testing.T) {
	room, player := dungeonRangedAITestRoom(protocol.EnemyArcher, nil)
	room.dungeon.Rooms = []protocol.DungeonRoom{{Column: 2, Row: 1, Width: 8, Height: 6}}
	room.setDungeonCombat(room.dungeon)
	enemy := &room.combat.enemies[0]
	hub := &onlineHub{}
	now := time.Now()
	threshold := protocol.Tile{Column: 9, Row: 3}
	setAITestPlayerTile(player, threshold)
	if hub.advanceDungeonRangedEnemies(room, now) || !enemy.aim.fireAt.IsZero() {
		t.Fatal("the archer aimed at a player in the threshold")
	}
	setAITestPlayerTile(player, protocol.Tile{Column: 8, Row: 3})
	if !hub.advanceDungeonRangedEnemies(room, now) || enemy.aim.fireAt.IsZero() {
		t.Fatal("the archer did not start aiming at a player inside the room")
	}
	setAITestPlayerTile(player, threshold)
	if !hub.advanceDungeonRangedEnemies(room, now.Add(protocol.ArcherWindup)) || !enemy.aim.fireAt.IsZero() ||
		len(room.combat.projectiles) != 0 || len(player.session.outgoing) != 0 {
		t.Fatal("the archer released a shot after the target left the room interior")
	}
}

func TestDungeonMeteorMageStopsAtCastingDistance(t *testing.T) {
	room, player := dungeonRangedAITestRoom(protocol.EnemyMeteorMage, nil)
	room.dungeon.Rooms = []protocol.DungeonRoom{{Column: 2, Row: 1, Width: 20, Height: 6}}
	room.setDungeonCombat(room.dungeon)
	playerTile := protocol.Tile{Column: 16, Row: 3}
	setAITestPlayerTile(player, playerTile)
	for range 25 {
		room.advanceDungeonEnemies(dungeonCombatInterval)
	}
	enemy := room.combat.enemies[0]
	distance := combatTileCenter(playerTile).x - enemy.position.x
	want := float64(protocol.DungeonMageRange - protocol.TileSize/2)
	if enemy.moving || math.Abs(distance-want) > 0.01 {
		t.Fatalf("mage stopped at %.2f pixels, want %.2f", distance, want)
	}
	if room.dungeonEnemyCanStrike(0, enemy.position) {
		t.Fatal("the mage could deal melee damage")
	}
}

func TestDungeonHealerRetreatsBehindItsGuard(t *testing.T) {
	room, player := dungeonSpellTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemyHealer, Tile: protocol.Tile{Column: 5, Row: 5}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 7, Row: 5}},
	})
	setAITestPlayerTile(player, protocol.Tile{Column: 4, Row: 5})
	healer, guard := &room.combat.enemies[0], &room.combat.enemies[1]
	start := healer.position.x
	for range 20 {
		room.advanceDungeonEnemies(dungeonCombatInterval)
	}
	gap := healer.position.x - guard.position.x
	if healer.position.x <= start || gap < protocol.TileSize || gap > protocol.DungeonHealRadius || healer.moving {
		t.Fatalf("healer did not settle behind its guard within healing range: healer %.1f, guard %.1f", healer.position.x, guard.position.x)
	}
	room.combat.enemyHP[1] = 0
	setAITestPlayerTile(player, enemyTile(healer.position))
	startPosition := healer.position
	if !room.advanceDungeonEnemies(dungeonCombatInterval) || healer.position == startPosition {
		t.Fatal("an unguarded healer did not retreat from a nearby player")
	}
}

func TestDungeonHealerWithdrawsFromMeleeReachEvenBehindGuard(t *testing.T) {
	room, player := dungeonSpellTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemyHealer, Tile: protocol.Tile{Column: 7, Row: 5}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 6, Row: 5}},
	})
	room.dungeon.Rooms = []protocol.DungeonRoom{{Column: 2, Row: 1, Width: 15, Height: 9}}
	room.setDungeonCombat(room.dungeon)
	playerTile := protocol.Tile{Column: 4, Row: 5}
	setAITestPlayerTile(player, playerTile)
	attacker := combatTileCenter(playerTile)
	healer, guard := &room.combat.enemies[0], &room.combat.enemies[1]
	start := healer.position
	spear, _ := protocol.Weapon(protocol.ItemSpear)
	spear.Damage = 1
	initialHP := room.combat.enemyHP[0]
	room.dungeonMelee(attacker, combatDirection(attacker, start), spear, player)
	if room.combat.enemyHP[0] != initialHP-1 || !healerBehindGuard(start, attacker, []combatPoint{guard.position}) {
		t.Fatal("the fixture must start within spear reach with an ally between the healer and player")
	}

	for range 28 {
		room.advanceDungeonEnemies(dungeonCombatInterval)
	}
	if healer.moving || healer.position == start || !healerBehindGuard(healer.position, attacker, []combatPoint{guard.position}) {
		t.Fatalf("healer did not settle behind its guard in healing range: healer %+v, guard %+v", healer.position, guard.position)
	}
	beforeStrike := room.combat.enemyHP[0]
	room.dungeonMelee(attacker, combatDirection(attacker, healer.position), spear, player)
	if room.combat.enemyHP[0] != beforeStrike {
		t.Fatalf("spear still reaches the healer after it withdrew to %+v", healer.position)
	}
}

func TestDungeonHealerFindsDryFallbackFromBlockedRetreat(t *testing.T) {
	room, player := dungeonSpellTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemyHealer, Tile: protocol.Tile{Column: 5, Row: 5}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 4, Row: 5}},
	})
	floor := room.dungeon
	floor.Rooms = []protocol.DungeonRoom{{Column: 2, Row: 1, Width: 15, Height: 9}}
	floor.Obstacles = []protocol.DungeonObstacle{
		{Tile: protocol.Tile{Column: 6, Row: 4}, Kind: protocol.ObstacleWater},
		{Tile: protocol.Tile{Column: 6, Row: 5}, Kind: protocol.ObstacleWater},
		{Tile: protocol.Tile{Column: 6, Row: 6}, Kind: protocol.ObstacleWater},
		{Tile: protocol.Tile{Column: 8, Row: 3}, Kind: protocol.ObstacleSpikes},
	}
	room.setDungeonCombat(floor)
	// This player is on the room perimeter, but away from its doorway and able to attack.
	setAITestPlayerTile(player, protocol.Tile{Column: 2, Row: 5})
	other := &onlinePlayer{id: "other", room: room, session: &onlineSession{}}
	other.combat.vitals = protocol.DefaultVitals()
	setAITestPlayerTile(other, protocol.Tile{Column: 15, Row: 5})
	room.members[other.id] = other
	healer := &room.combat.enemies[0]
	start := healer.position
	for range 50 {
		healer.pathLen = 0
		room.moveDungeonEnemy(healer, protocol.EnemyHealer, room.dungeonEnemyTargets(), make(map[enemyRouteKey][]uint8), dungeonCombatInterval)
		if !room.enemyAllowsTile(healer.home, enemyTile(healer.position)) {
			t.Fatalf("retreat left the room interior or crossed water at %+v", healer.position)
		}
	}
	if healer.position == start || room.dungeonObstacleAt(enemyTile(healer.position)) != "" {
		t.Fatalf("healer failed to find a dry fallback from %+v: settled at %+v", start, healer.position)
	}
	threats := room.healerThreatsInRoom(healer.home, room.dungeonEnemyTargets())
	if len(threats) != 2 || !room.scoreHealerSpot(healer.home, healer.position, threats, nil, 0).safe {
		t.Fatalf("healer position %+v is still exposed to the perimeter player or the other player", healer.position)
	}
}

func TestDungeonEnemyPatrolsItsRoomAfterInvestigatingLastSeen(t *testing.T) {
	room, player := dungeonAITestRoom(nil)
	home := protocol.DungeonRoom{Column: 1, Row: 1, Width: 6, Height: 6}
	room.dungeon.Rooms = []protocol.DungeonRoom{home}
	room.setDungeonCombat(room.dungeon)
	enemy := &room.combat.enemies[0]
	seen := protocol.Tile{Column: 5, Row: 3}
	setAITestPlayerTile(player, seen)
	room.advanceDungeonEnemies(dungeonCombatInterval)
	setAITestPlayerTile(player, protocol.Tile{Column: 9, Row: 3})

	last := combatTileCenter(seen)
	for range 20 {
		if !enemy.hasLastSeen {
			break
		}
		room.advanceDungeonEnemies(dungeonCombatInterval)
	}
	if enemy.position != last || enemy.hasLastSeen {
		t.Fatalf("the enemy did not investigate last-seen position first: %+v", enemy)
	}

	sawPath := false
	for range 70 {
		room.advanceDungeonEnemies(dungeonCombatInterval)
		if !enemyRoomInterior(home).Contains(enemyTile(enemy.position)) || enemy.hasLastSeen {
			t.Fatalf("the enemy left its patrol room or acquired the hidden player: %+v", enemy)
		}
		snapshot := room.combat.snapshot()
		if len(snapshot.EnemyPaths) > 0 && len(snapshot.EnemyPaths[0]) > 0 {
			sawPath = true
			for _, tile := range snapshot.EnemyPaths[0] {
				if !enemyRoomInterior(home).Contains(tile) || !room.dungeonWalkable(tile) {
					t.Fatalf("patrol path exits the room or crosses an obstacle at %+v", tile)
				}
			}
		}
	}
	if enemy.position == last || !sawPath {
		t.Fatal("the enemy did not patrol or did not publish its route")
	}
}

func TestOnlineDungeonEnemyTracksSharedLastSeenPosition(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	lobby := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)

	floor := dungeonAITestFloor(nil)
	hub.mu.Lock()
	hub.switchRoomWorld(hub.players[identity.ID].room, protocol.DungeonWorld(1), floor)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)
	seen := combatTileCenter(protocol.Tile{Column: 5, Row: 3})
	sendOnline(t, host, onlinePosition(lobby.Room, first.World, float32(seen.x), float32(seen.y), false))
	moving := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil &&
			len(message.Combat.EnemyPositions) == 1 && message.Combat.EnemyPositions[0].Moving
	}
	hostPursuit := readOnlineUntil(t, host, moving)
	guestPursuit := readOnlineUntil(t, guest, moving)
	if hostPursuit.Combat.EnemyPositions[0] != guestPursuit.Combat.EnemyPositions[0] {
		t.Fatal("players saw different enemy pursuit positions")
	}
	hidden := combatTileCenter(protocol.Tile{Column: 9, Row: 3})
	sendOnline(t, host, onlinePosition(lobby.Room, first.World, float32(hidden.x), float32(hidden.y), false))
	stopped := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil &&
			len(message.Combat.EnemyPositions) == 1 && !message.Combat.EnemyPositions[0].Moving
	}
	want := protocol.DungeonEnemyState{X: float32(seen.x), Y: float32(seen.y)}
	hostStopped := readOnlineUntil(t, host, stopped)
	guestStopped := readOnlineUntil(t, guest, stopped)
	if hostStopped.Combat.EnemyPositions[0] != want || guestStopped.Combat.EnemyPositions[0] != want {
		t.Fatalf("the party did not see the enemy stop at its last-seen position: %+v %+v",
			hostStopped.Combat.EnemyPositions, guestStopped.Combat.EnemyPositions)
	}
}

func dungeonAITestFloor(crates []protocol.Tile) *protocol.DungeonFloor {
	return &protocol.DungeonFloor{
		Width: 14, Height: 8, Level: 1,
		Tiles: strings.Join([]string{
			"##############",
			"#............#",
			"#......#.....#",
			"#......#.....#",
			"#......#.....#",
			"#......#.....#",
			"#............#",
			"##############",
		}, ""),
		Spawn:   protocol.Tile{Column: 2, Row: 6},
		Exit:    protocol.Tile{Column: 11, Row: 6},
		Enemies: []protocol.EnemySpawn{{Tile: protocol.Tile{Column: 3, Row: 3}, Kind: protocol.EnemySkeleton}},
		Crates:  crates,
	}
}

func dungeonAITestRoom(crates []protocol.Tile) (*onlineRoom, *onlinePlayer) {
	floor := dungeonAITestFloor(crates)
	room := &onlineRoom{id: "room-1", world: protocol.DungeonWorld(1)}
	player := &onlinePlayer{id: "player", room: room, session: &onlineSession{}}
	room.members = map[string]*onlinePlayer{player.id: player}
	room.setDungeonCombat(floor)
	room.dungeon = floor
	return room, player
}

func setAITestPlayerTile(player *onlinePlayer, tile protocol.Tile) {
	position := combatTileCenter(tile)
	player.position = protocol.PlayerState{ID: player.id, X: float32(position.x), Y: float32(position.y)}
}
