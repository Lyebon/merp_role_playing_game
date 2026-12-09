package main

import (
	"fmt"

	"github.com/lyebon/merp_role_playing_game/internal/personaje"
)

func PedidoDeConstRaza(s *State) {
	personaje.ConstructorDeRaza(s)
	fmt.Println("esto llama al creador de raza")
}
