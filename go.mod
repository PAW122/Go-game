module game

go 1.22.1

require (
	github.com/PAW122/Go-game/engine v0.0.0
	github.com/gen2brain/raylib-go/raylib v0.0.0-20240807111636-8861ee437da9
	github.com/gorilla/websocket v1.5.3
	github.com/patrickmn/go-cache v2.1.0+incompatible
)

replace github.com/PAW122/Go-game/engine => ./engine

require (
	github.com/ebitengine/purego v0.7.1 // indirect
	golang.org/x/exp v0.0.0-20240808152545-0cdaa3abc0fa // indirect
	golang.org/x/sys v0.24.0 // indirect
)
