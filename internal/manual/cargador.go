package manual

import Merp "github.com/lyebon/merp_role_playing_game/internal/manual/merp_manual_struct"

func CargadorRaza() (Merp.TiposRaza, error) {
	infoCargada, err := lector[Merp.TiposRaza]("raza.json")
	if err != nil {
		return Merp.TiposRaza{}, err
	}
	return infoCargada, nil
}

func CargadorProfesion() (Merp.Profesiones, error) {
	infoCargada, err := lector[Merp.Profesiones]("profesion.json")
	if err != nil {
		return Merp.Profesiones{}, err
	}
	return infoCargada, nil
}

func CargadorTablaBonifCar() ([]Merp.TablaBonifCar, error) {
	infoCargada, err := lector[[]Merp.TablaBonifCar]("profesion.json")
	if err != nil {
		return []Merp.TablaBonifCar{}, err
	}
	return infoCargada, nil
}
