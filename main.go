package main

import (
	"log"

	jsonfiles "github.com/lyebon/merp_role_playing_game/internal/json_files"
)

type State struct {
	Rules *TablasDeReglas
}

type TablasDeReglas struct {
	Adolescencia *jsonfiles.TablaDeAdolescencia
	BonifCaract  *jsonfiles.TablaDeBonificadorCar
	Historial    *jsonfiles.TablaDeHistorial
	IdiomasRaza  *jsonfiles.TablaDeIdiomasRaza
	BonusRaza    *jsonfiles.TablaDeBonusRaza
	Profesiones  *jsonfiles.TablaDeProfesiones
	LVLUP        *jsonfiles.TablaDeDesarrolloLVL
	Razas        *jsonfiles.TablaDeRazas
}

func main() {
	var stt *State
	stt, err := cargadorDeReglas(stt)
	if err != nil {
		log.Fatalf("error cargando las reglas %v", err)
	}
}
