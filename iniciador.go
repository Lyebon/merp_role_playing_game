package main

import (
	"github.com/Lyebon/merp_role_playing_game/internal/manual"
	"github.com/Lyebon/merp_role_playing_game/internal/manual/merp"
)

type Config struct {
	reglasRaza      map[string]merp.EstructuraBasicaRaza
	reglasProfesion map[string]merp.EstructuraBasicaProfesion
	tablasBonifCar  merp.TablaBonifCar
	tablasHistorial merp.TablaHistorial
	tablaRaza       merp.TablaRaza
}

func iniciador() (*Config, error) {
	cfg := &Config{}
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

	cfg.reglasRaza = rza
	cfg.reglasProfesion = pfsn
	cfg.tablasBonifCar = tbc
	cfg.tablasHistorial = ths
	cfg.tablaRaza = trz

	return cfg, nil
}
