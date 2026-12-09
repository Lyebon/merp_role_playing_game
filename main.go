package main

import (
	"log"

	jsonfiles "github.com/lyebon/merp_role_playing_game/internal/json_files"
	"github.com/lyebon/merp_role_playing_game/internal/reglas"
)

type State struct {
	Rules *reglas.TablasDeReglas
}

func main() {
	rules := reglas.TablasDeReglas{}
	rule_load, err := jsonfiles.CargadorDeReglas(&rules)
	if err != nil {
		log.Fatalf("error cargando las reglas %v", err)
	}

	stt := &State{
		Rules: rule_load,
	}

	PedidoDeConstRaza(stt)

}
