package main

import (
	jsonfiles "github.com/lyebon/merp_role_playing_game/internal/json_files"
)

func cargadorDeReglas(s *State) (*State, error) {
	adolescencia, err := jsonfiles.Lector[jsonfiles.TablaDeAdolescencia]("character_rules/adolescencia.json")
	if err != nil {
		return s, err
	}
	bonifCaract, err := jsonfiles.Lector[jsonfiles.TablaDeBonificadorCar]("character_rules/bonificadores_caracteristicas.json")
	if err != nil {
		return s, err
	}
	historial, err := jsonfiles.Lector[jsonfiles.TablaDeHistorial]("character_rules/historial.json")
	if err != nil {
		return s, err
	}
	idiomasRaza, err := jsonfiles.Lector[jsonfiles.TablaDeIdiomasRaza]("character_rules/idiomas_raza.json")
	if err != nil {
		return s, err
	}
	bonusRaza, err := jsonfiles.Lector[jsonfiles.TablaDeBonusRaza]("character_rules/bonus_raza.json")
	if err != nil {
		return s, err
	}
	profesiones, err := jsonfiles.Lector[jsonfiles.TablaDeProfesiones]("character_rules/profesiones.json")
	if err != nil {
		return s, err
	}
	lvlUp, err := jsonfiles.Lector[jsonfiles.TablaDeDesarrolloLVL]("character_rules/desarrollo_lvl.json")
	if err != nil {
		return s, err
	}
	razas, err := jsonfiles.Lector[jsonfiles.TablaDeRazas]("character_rules/adolescencia.json")
	if err != nil {
		return s, err
	}

	s.Rules.Adolescencia = &adolescencia
	s.Rules.BonifCaract = &bonifCaract
	s.Rules.Historial = &historial
	s.Rules.IdiomasRaza = &idiomasRaza
	s.Rules.BonusRaza = &bonusRaza
	s.Rules.Profesiones = &profesiones
	s.Rules.LVLUP = &lvlUp
	s.Rules.Razas = &razas

	return s, err
}
