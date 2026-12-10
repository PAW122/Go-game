package controls

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Action int

const (
	MoveUp Action = iota
	MoveDown
	MoveLeft
	MoveRight
	Inventory
	ToggleMusic
	ToggleMinimap
	actionCount
)

var Actions = []Action{MoveUp, MoveDown, MoveLeft, MoveRight, Inventory, ToggleMusic, ToggleMinimap}

var actions = [actionCount]struct {
	id        string
	label     string
	key       int32
	alternate int32
}{
	{"move_up", "Move up", rl.KeyW, rl.KeyUp},
	{"move_down", "Move down", rl.KeyS, rl.KeyDown},
	{"move_left", "Move left", rl.KeyA, rl.KeyLeft},
	{"move_right", "Move right", rl.KeyD, rl.KeyRight},
	{"inventory", "Open inventory", rl.KeyQ, rl.KeyNull},
	{"music", "Pause / resume music", rl.KeyP, rl.KeyNull},
	{"minimap", "Change minimap mode", rl.KeyM, rl.KeyNull},
}

func (a Action) Label() string {
	return actions[a].label
}

type Bindings [actionCount]int32

func (b *Bindings) Reset() {
	for _, action := range Actions {
		b[action] = actions[action].key
	}
}

func (b Bindings) Key(action Action) int32 {
	return b[action]
}

func (b Bindings) Down(action Action) bool {
	if rl.IsKeyDown(b.Key(action)) {
		return true
	}
	alternate := actions[action].alternate
	if alternate == rl.KeyNull {
		return false
	}
	for _, other := range Actions {
		if other != action && b[other] == alternate {
			return false
		}
	}
	return rl.IsKeyDown(alternate)
}

// Rebind swaps the previous key into any action already using the new key.
func (b *Bindings) Rebind(action Action, key int32) bool {
	// Reserve the pause, interaction, chat and screenshot shortcuts.
	if key == rl.KeyEscape || key == rl.KeyE || key == rl.KeySlash || key == rl.KeyF12 || KeyName(key) == "" {
		return false
	}
	for _, other := range Actions {
		if other != action && b[other] == key {
			b[other] = b[action]
			break
		}
	}
	b[action] = key
	return true
}

func (b Bindings) Values() map[string]int32 {
	keys := make(map[string]int32, len(Actions))
	for _, action := range Actions {
		keys[actions[action].id] = b[action]
	}
	return keys
}

func (b *Bindings) Restore(keys map[string]int32) {
	b.Reset()
	for _, action := range Actions {
		if key, ok := keys[actions[action].id]; ok {
			b.Rebind(action, key)
		}
	}
}

var namedKeys = map[int32]string{
	rl.KeySpace:        "Space",
	rl.KeyEscape:       "Esc",
	rl.KeyEnter:        "Enter",
	rl.KeyTab:          "Tab",
	rl.KeyBackspace:    "Backspace",
	rl.KeyInsert:       "Insert",
	rl.KeyDelete:       "Delete",
	rl.KeyRight:        "Right",
	rl.KeyLeft:         "Left",
	rl.KeyDown:         "Down",
	rl.KeyUp:           "Up",
	rl.KeyPageUp:       "Page Up",
	rl.KeyPageDown:     "Page Down",
	rl.KeyHome:         "Home",
	rl.KeyEnd:          "End",
	rl.KeyLeftShift:    "Left Shift",
	rl.KeyRightShift:   "Right Shift",
	rl.KeyLeftControl:  "Left Ctrl",
	rl.KeyRightControl: "Right Ctrl",
	rl.KeyLeftAlt:      "Left Alt",
	rl.KeyRightAlt:     "Right Alt",
	rl.KeyKpDecimal:    "Num .",
	rl.KeyKpDivide:     "Num /",
	rl.KeyKpMultiply:   "Num *",
	rl.KeyKpSubtract:   "Num -",
	rl.KeyKpAdd:        "Num +",
	rl.KeyKpEnter:      "Num Enter",
	rl.KeyKpEqual:      "Num =",
}

func KeyName(key int32) string {
	switch {
	case key >= rl.KeyA && key <= rl.KeyZ, key >= rl.KeyZero && key <= rl.KeyNine:
		return string(rune(key))
	case key >= rl.KeyF1 && key <= rl.KeyF12:
		return fmt.Sprintf("F%d", key-rl.KeyF1+1)
	case key >= rl.KeyKp0 && key <= rl.KeyKp9:
		return fmt.Sprintf("Num %d", key-rl.KeyKp0)
	}
	switch key {
	case rl.KeyApostrophe, rl.KeyComma, rl.KeyMinus, rl.KeyPeriod, rl.KeySlash, rl.KeySemicolon,
		rl.KeyEqual, rl.KeyLeftBracket, rl.KeyBackSlash, rl.KeyRightBracket, rl.KeyGrave:
		return string(rune(key))
	default:
		return namedKeys[key]
	}
}
