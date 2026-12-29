package main

import (
	"fmt"
)

func comandoNombre(cfg *config, rest ...string) error {
	fmt.Printf("\nEl nombre del personaje cambio a %s\n", rest[0])
	return nil
}
