package main

import (
	"flag"
	"fmt"
	"os"

	"game/server"
)

func main() {
	config := flag.String("config", "", "server configuration file")
	flag.Parse()

	if err := server.StartServer(*config); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
