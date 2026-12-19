package manual

import merp "github.com/Lyebon/merp_role_playing_game/internal/manual/merp"

func CargadorRaza() (map[string]merp.EstructuraBasicaRaza, error) {
	infoCargada, err := lector[map[string]merp.EstructuraBasicaRaza]("raza.json")
	if err != nil {
		return map[string]merp.EstructuraBasicaRaza{}, err
	}
	return infoCargada, nil
}

func CargadorProfesion() (merp.Profesiones, error) {
	infoCargada, err := lector[merp.Profesiones]("profesion.json")
	if err != nil {
		return merp.Profesiones{}, err
	}
	return infoCargada, nil
}

func CargadorTablaBonifCar() ([]merp.TablaBonifCar, error) {
	infoCargada, err := lector[[]merp.TablaBonifCar]("bonificador_caracteristicas.json")
	if err != nil {
		return []merp.TablaBonifCar{}, err
	}
	return infoCargada, nil
}
