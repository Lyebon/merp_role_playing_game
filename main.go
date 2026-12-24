package main

import (
	"fmt"
	"log"

	"github.com/Lyebon/merp_role_playing_game/internal/manual/merp"
)

type Config struct {
	reglasRaza      map[string]merp.EstructuraBasicaRaza
	reglasProfesion merp.Profesiones
	tablasHistorial merp.TablaHistorial
}

func main() {
	var cfg *Config
	cfg, err := cfg.iniciador()

	if err != nil {
		log.Fatalf("Las tablas o reglas no pudieron cargarse", err)
	}

	cfg.imprimirRazas()
	fmt.Println(cfg.reglasProfesion)
}
