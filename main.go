package main

import (
	"fmt"
	"log"

	"github.com/lyebon/merp_role_playing_game/internal/manual"
)

func main() {
	reglasRaza, err := manual.Loader()
	if err != nil {
		log.Fatalf("Error: Las reglas no pudieron cargar %v", err)
	}
	fmt.Println(reglasRaza)
}
