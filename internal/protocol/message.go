package protocol

const (
	WorldLobby    = "lobby"
	WorldPractice = "practice"
	WorldDungeon  = "dungeon"
)

// OnlineVersion changes when the online lobby requires a coordinated client and server update.
const OnlineVersion = 11

const ActionVersionMismatch = "version_mismatch"

type Message struct {
	Action      string  `json:"action"`
	Version     int     `json:"version,omitempty"`
	Direction   int     `json:"direction,omitempty"`
	X           float32 `json:"x,omitempty"`
	Y           float32 `json:"y,omitempty"`
	ID          string  `json:"id,omitempty"`
	World       string  `json:"world,omitempty"`
	PlayerFrame int     `json:"player_frame,omitempty"`
	ControlSum  uint32  `json:"control_sum,omitempty"`
	PlayerSrcX  float32 `json:"player_src_x,omitempty"`
	PlayerSrcY  float32 `json:"player_src_y,omitempty"`

	Name           string              `json:"name,omitempty"`
	Token          string              `json:"token,omitempty"`
	Room           string              `json:"room,omitempty"`
	Host           string              `json:"host,omitempty"`
	Target         string              `json:"target,omitempty"`
	InviteID       string              `json:"invite_id,omitempty"`
	Text           string              `json:"text,omitempty"`
	Players        []Presence          `json:"players,omitempty"`
	States         []PlayerState       `json:"states,omitempty"`
	Dungeon        *DungeonFloor       `json:"dungeon,omitempty"`
	DungeonClock   *DungeonClock       `json:"dungeon_clock,omitempty"`
	Paused         bool                `json:"paused,omitempty"`
	Ghost          bool                `json:"ghost,omitempty"`
	Item           ItemKind            `json:"item,omitempty"`
	DropID         uint64              `json:"drop_id,omitempty"`
	HotbarSlot     int                 `json:"hotbar_slot,omitempty"`
	Combat         *DungeonCombat      `json:"combat,omitempty"`
	Discoveries    *DungeonDiscoveries `json:"discoveries,omitempty"`
	Attack         *DungeonAttack      `json:"attack,omitempty"`
	Projectile     *DungeonProjectile  `json:"projectile,omitempty"`
	Impact         *DungeonImpact      `json:"impact,omitempty"`
	Seq            uint64              `json:"seq,omitempty"`
	ClientTime     int64               `json:"client_time,omitempty"`
	ServerTime     int64               `json:"server_time,omitempty"`
	MusicEpoch     int64               `json:"music_epoch,omitempty"`
	Moving         bool                `json:"moving,omitempty"`
	AnimationStart int64               `json:"animation_start,omitempty"`
}

type PlayerState struct {
	ID             string  `json:"id"`
	World          string  `json:"world,omitempty"`
	Direction      int     `json:"direction,omitempty"`
	X              float32 `json:"x,omitempty"`
	Y              float32 `json:"y,omitempty"`
	PlayerFrame    int     `json:"player_frame,omitempty"`
	PlayerSrcX     float32 `json:"player_src_x,omitempty"`
	PlayerSrcY     float32 `json:"player_src_y,omitempty"`
	Seq            uint64  `json:"seq,omitempty"`
	ServerTime     int64   `json:"server_time,omitempty"`
	Moving         bool    `json:"moving,omitempty"`
	Ghost          bool    `json:"ghost,omitempty"`
	AnimationStart int64   `json:"animation_start,omitempty"`
}

type Presence struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Room   string `json:"room,omitempty"`
	Online bool   `json:"online"`
}

const MaxChatRunes = 120

func PositionChecksum(x, y float32) uint32 {
	return uint32(int32(x*1000)*31 + int32(y*1000))
}
