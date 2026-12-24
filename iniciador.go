package main

import (
	"log"

	Loader "github.com/Lyebon/merp_role_playing_game/internal/manual"
)

func (cfg *Config) iniciador() (*Config, error) {
	rza, err := Loader.CargadorRaza()
	if err != nil {
		log.Fatal("error: manual de razas no cargo\n", err)
	}

	pfsn, err := Loader.CargadorProfesion()
	if err != nil {
		log.Fatal("error: manual de profesiones no cargo\n", err)
	}

	cfg.reglasRaza = rza
	cfg.reglasProfesion = pfsn
	return cfg, nil
}
