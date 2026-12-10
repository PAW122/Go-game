package main

import (
	"flag"
	"fmt"
	"os"

	"game/internal/client"
	"game/internal/gameclient"
	"game/internal/mapeditor"
	"game/server"
)

func main() {
	editorMode := flag.Bool("editor", false, "open the map editor")
	serverMode := flag.Bool("server", false, "start the multiplayer server")
	flag.Bool("join", false, "connect on startup (also the default)")
	host := flag.String("ip", "127.0.0.1", "local server IP address or hostname")
	port := flag.Int("port", 3000, "server port")
	password := flag.String("password", "password", "server password")
	name := flag.String("name", "", "multiplayer display name")
	config := flag.String("config", "", "server configuration file")
	noMusic := flag.Bool("no-music", false, "start the game without music")
	flag.Parse()

	address := gameclient.OnlineAddress{Host: *host, Port: *port, Password: *password}
	if err := run(*editorMode, *serverMode, address, *name, *config, *noMusic); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(editorMode, serverMode bool, address gameclient.OnlineAddress, name, config string, noMusic bool) error {
	switch {
	case editorMode:
		mapeditor.StartMapEditor()
		return nil
	case serverMode:
		return server.StartServer(config)
	default:
		if address.Host == "" || address.Port < 1 || address.Port > 65535 {
			return fmt.Errorf("provide a local server address and a port between 1 and 65535")
		}
		return client.Run(address, name, noMusic)
	}
}
