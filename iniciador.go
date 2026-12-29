package main

import (
	"github.com/Lyebon/merp_role_playing_game/internal/manual"
)

func iniciador() (*config, error) {
	cfg := &config{}
	rza, err := manual.CargadorRaza()
	if err != nil {
		return cfg, err
	}

	pfsn, err := manual.CargadorProfesion()
	if err != nil {
		return cfg, err
	}

	tbc, err := manual.CargadorTablaBonifCar()
	if err != nil {
		return cfg, err
	}

	ths, err := manual.CargadorTablaHistorial()
	if err != nil {
		return cfg, err
	}

	trz, err := manual.CargadorTablaRaza()
	if err != nil {
		return cfg, err
	}

	cfg.listaComandosRepl = getComandosRepl()
	cfg.listaComandosNuevo = getComandosNuevo()
	cfg.reglasRaza = rza
	cfg.reglasProfesion = pfsn
	cfg.tablasBonifCar = tbc
	cfg.tablasHistorial = ths
	cfg.tablaRaza = trz

	return cfg, nil
}
