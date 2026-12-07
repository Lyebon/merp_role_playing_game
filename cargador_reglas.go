package main

import (
	jsonfiles "github.com/lyebon/merp_role_playing_game/internal/json_files"
)

func cargadorDeReglas(t *TablasDeReglas) (*TablasDeReglas, error) {
	adolescencia, err := jsonfiles.Lector[jsonfiles.TablaDeAdolescencia]("adolescencia.json")
	if err != nil {
		return t, err
	}

	bonifCaract, err := jsonfiles.Lector[jsonfiles.TablaDeBonificadorCar]("bonificador_caracteristicas.json")
	if err != nil {
		return t, err
	}

	bonusRaza, err := jsonfiles.Lector[jsonfiles.TablaDeBonusRaza]("bonus_raza.json")
	if err != nil {
		return t, err
	}

	lvlUp, err := jsonfiles.Lector[jsonfiles.TablaDeDesarrolloLVL]("desarrollo_lvl.json")
	if err != nil {
		return t, err
	}

	historial, err := jsonfiles.Lector[jsonfiles.TablaDeHistorial]("historial.json")
	if err != nil {
		return t, err
	}

	idiomasRaza, err := jsonfiles.Lector[jsonfiles.TablaDeIdiomasRaza]("idiomas_raza.json")
	if err != nil {
		return t, err
	}

	profesiones, err := jsonfiles.Lector[jsonfiles.TablaDeProfesiones]("profesion.json")
	if err != nil {
		return t, err
	}

	razas, err := jsonfiles.Lector[jsonfiles.TablaDeRazas]("tabla_razas.json")
	if err != nil {
		return t, err
	}

	t.Adolescencia = adolescencia
	t.BonifCaract = bonifCaract
	t.Historial = historial
	t.IdiomasRaza = idiomasRaza
	t.BonusRaza = bonusRaza
	t.Profesiones = profesiones
	t.LVLUP = lvlUp
	t.Razas = razas

	return t, err
}
