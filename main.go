package main

import (
	"fmt"
	"log"

	Loader "github.com/lyebon/merp_role_playing_game/internal/manual"
	Merp "github.com/lyebon/merp_role_playing_game/internal/manual/merp_manual_struct"
)

type apiConfig struct {
	reglasRaza      *Merp.TiposRaza
	reglasProfesion *Merp.Profesiones
}

func main() {
	rza, err := Loader.CargadorRaza()
	if err != nil {
		log.Fatal("error: manual de razas no cargo - &v", err)
	}

	pfsn, err := Loader.CargadorProfesion()
	if err != nil {
		log.Fatal("error: manual de profesiones no cargo - &v", err)
	}

	cfg := apiConfig{
		reglasRaza:      &rza,
		reglasProfesion: &pfsn,
	}

	fmt.Println(cfg.reglasRaza)
	fmt.Println(cfg.reglasProfesion)
}
