package manual

import merp "github.com/Lyebon/merp_role_playing_game/internal/manual/merp"

func CargadorTablaBonifCar() ([]merp.TablaBonifCar, error) {
	infoCargada, err := lector[[]merp.TablaBonifCar]("bonificador_caracteristicas.json")
	if err != nil {
		return []merp.TablaBonifCar{}, err
	}
	return infoCargada, nil
}

func CargadorTablaHistorial() (merp.TablaHistorial, error) {
	infoCargada, err := lector[merp.TablaHistorial]("historial.json")
	if err != nil {
		return merp.TablaHistorial{}, err
	}
	return infoCargada, nil
}

func CargadorTablaRaza() (merp.TablaRaza, error) {
	infoCargada, err := lector[merp.TablaRaza]("historial.json")
	if err != nil {
		return merp.TablaRaza{}, err
	}
	return infoCargada, nil
}
