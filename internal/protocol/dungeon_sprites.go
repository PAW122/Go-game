package protocol

const (
	EnemySpriteScale        = 2
	EnemySpriteBottomOffset = 6
	DungeonWeaponGripY      = 4
)

func EnemySpriteDimensions(kind string) (width, height int) {
	if kind == EnemySlime {
		return 18, 12
	}
	if kind == EnemyMimic {
		return 16, 12
	}
	return 16, 16
}
