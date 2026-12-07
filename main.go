package main

import (
	"fmt"
	"log"

	jsonfiles "github.com/lyebon/merp_role_playing_game/internal/json_files"
)

type State struct {
	Rules *TablasDeReglas
}

type TablasDeReglas struct {
	Adolescencia jsonfiles.TablaDeAdolescencia
	BonifCaract  jsonfiles.TablaDeBonificadorCar
	Historial    jsonfiles.TablaDeHistorial
	IdiomasRaza  jsonfiles.TablaDeIdiomasRaza
	BonusRaza    jsonfiles.TablaDeBonusRaza
	Profesiones  jsonfiles.TablaDeProfesiones
	LVLUP        jsonfiles.TablaDeDesarrolloLVL
	Razas        jsonfiles.TablaDeRazas
}

func main() {
	rules := TablasDeReglas{}
	rule_load, err := cargadorDeReglas(&rules)
	if err != nil {
		log.Fatalf("error cargando las reglas %v", err)
	}

	stt := &State{
		Rules: rule_load,
	}
	fmt.Printf("%v", stt.Rules.Adolescencia.Beornida.PuntosHistorial)
}
