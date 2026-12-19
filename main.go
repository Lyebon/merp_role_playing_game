package main

import (
	"fmt"
	"log"

	Loader "github.com/Lyebon/merp_role_playing_game/internal/manual"
	"github.com/Lyebon/merp_role_playing_game/internal/manual/merp"
)

type apiConfig struct {
	reglasRaza      map[string]merp.EstructuraBasicaRaza
	reglasProfesion merp.Profesiones
}

func main() {
	rza, err := Loader.CargadorRaza()
	if err != nil {
		log.Fatal("error: manual de razas no cargo\n", err)
	}

	pfsn, err := Loader.CargadorProfesion()
	if err != nil {
		log.Fatal("error: manual de profesiones no cargo\n", err)
	}

	cfg := apiConfig{
		reglasRaza:      rza,
		reglasProfesion: pfsn,
	}

	cfg.imprimirRazas()
	fmt.Println(cfg.reglasProfesion)
}
