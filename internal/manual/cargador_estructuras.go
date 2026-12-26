package manual

import merp "github.com/Lyebon/merp_role_playing_game/internal/manual/merp"

func CargadorRaza() (map[string]merp.EstructuraBasicaRaza, error) {
	infoCargada, err := lector[map[string]merp.EstructuraBasicaRaza]("raza.json")
	if err != nil {
		return map[string]merp.EstructuraBasicaRaza{}, err
	}
	return infoCargada, nil
}

func CargadorProfesion() (map[string]merp.EstructuraBasicaProfesion, error) {
	infoCargada, err := lector[map[string]merp.EstructuraBasicaProfesion]("profesion.json")
	if err != nil {
		return map[string]merp.EstructuraBasicaProfesion{}, err
	}
	return infoCargada, nil
}
