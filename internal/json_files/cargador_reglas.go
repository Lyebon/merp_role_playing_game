package jsonfiles

import (
	"github.com/lyebon/merp_role_playing_game/internal/reglas"
)

func CargadorDeReglas(t *reglas.TablasDeReglas) (*reglas.TablasDeReglas, error) {
	adolescencia, err := Lector[reglas.TablaDeAdolescencia]("adolescencia.json")
	if err != nil {
		return t, err
	}

	bonifCaract, err := Lector[reglas.TablaDeBonificadorCar]("bonificador_caracteristicas.json")
	if err != nil {
		return t, err
	}

	bonusRaza, err := Lector[reglas.TablaDeBonusRaza]("bonus_raza.json")
	if err != nil {
		return t, err
	}

	lvlUp, err := Lector[reglas.TablaDeDesarrolloLVL]("desarrollo_lvl.json")
	if err != nil {
		return t, err
	}

	historial, err := Lector[reglas.TablaDeHistorial]("historial.json")
	if err != nil {
		return t, err
	}

	idiomasRaza, err := Lector[reglas.TablaDeIdiomasRaza]("idiomas_raza.json")
	if err != nil {
		return t, err
	}

	profesiones, err := Lector[reglas.TablaDeProfesiones]("profesion.json")
	if err != nil {
		return t, err
	}

	razas, err := Lector[reglas.TablaDeRazas]("tabla_razas.json")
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
