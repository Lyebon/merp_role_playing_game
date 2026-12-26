package main

import (
	"fmt"
	"log"
)

func main() {
	cfg, err := iniciador()

	if err != nil {
		log.Fatalf("Las tablas o reglas no pudieron cargarse %v", err)
	}

	cfg.imprimirRazas()
	fmt.Println()
	cfg.imprimirProfesiones()
}
