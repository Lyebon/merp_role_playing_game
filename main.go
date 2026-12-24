package main

import (
	"log"
)

func main() {
	cfg, err := iniciador()

	if err != nil {
		log.Fatalf("Las tablas o reglas no pudieron cargarse %v", err)
	}

	cfg.imprimirRazas()
}
