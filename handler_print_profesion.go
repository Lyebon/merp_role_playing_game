package main

import (
	"fmt"
)

func (cfg *Config) imprimirProfesiones() {
	fmt.Printf("Guerrero:\n %v\n", cfg.reglasProfesion["guerrero"])
	fmt.Printf("Explorador:\n %v\n", cfg.reglasProfesion["explorador"])
	fmt.Printf("Mago:\n %v\n", cfg.reglasProfesion["mago"])
	fmt.Printf("Animista:\n %v\n", cfg.reglasProfesion["animista"])
	fmt.Printf("Montaraz:\n %v\n", cfg.reglasProfesion["montaraz"])
	fmt.Printf("Bardo:\n %v\n", cfg.reglasProfesion["bardo"])
}
