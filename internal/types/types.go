package types

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type PlayerObj struct {
	Hp    int32
	MaxHp int32
	Eq    PlayerEq
}

type PlayerEq struct {
	MaxSlots  int
	FreeSlots int
	ItemsList []Item
	// lista int z id ItemList np pierwszy item na pasku to np Itemslist[3] (4 intem w eq list)
	SelectBar []int
}

type Item struct {
	Name string
	Icon string
	Data any
}

type ButtonList []Button

type Button struct {
	Rect   rl.Rectangle
	Action func()
}

type Settings struct {
	AudioVolume      float32
	MusicDisabled    bool
	ShowFPS          bool
	ShowEnemyPaths   bool
	ShowEnemyLevels  bool
	MusicStream      *rl.Music
	ItemListMaxSlots int
}
