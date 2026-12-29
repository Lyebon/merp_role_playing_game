package main

import (
	"fmt"
	"log"

	"github.com/Lyebon/merp_role_playing_game/internal/manual/merp"
)

type config struct {
	reglasRaza         map[string]merp.EstructuraBasicaRaza
	reglasProfesion    map[string]merp.EstructuraBasicaProfesion
	tablasBonifCar     merp.TablaBonifCar
	tablasHistorial    merp.TablaHistorial
	tablaRaza          merp.TablaRaza
	listaComandosRepl  map[string]cliComando
	listaComandosNuevo map[string]cliComando
}

func main() {
	fmt.Println("=========================================")
	fmt.Println("Bienvenidos al creador de personajes MERP")
	fmt.Println("=========================================")
	cfg, err := iniciador()
	if err != nil {
		log.Fatalf("Las tablas o reglas no pudieron cargarse %v", err)
	}
	fmt.Println("Tablas, reglas y comandos cargados")
	fmt.Println()
	fmt.Println("Puedes usar el comando ayuda para ver la lista de comandos")
	repl(cfg)
}
