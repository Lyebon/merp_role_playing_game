package main

import (
	"fmt"
	"os"
)

func comandoAyudaRepl(cfg *config, rest ...string) error {
	fmt.Println("Esta es la lista de comandos disponibles:\n")
	for _, comando := range cfg.listaComandosRepl {
		fmt.Printf("  - %s\n", comando.nombre)
		fmt.Printf("  - %s\n", comando.descripcion)
		fmt.Println()
	}
	return nil
}

func comandoAyudaNuevo(cfg *config, rest ...string) error {
	fmt.Println("Esta es la lista de comandos disponibles:\n")
	for _, comando := range cfg.listaComandosNuevo {
		fmt.Printf("  - %s\n", comando.nombre)
		fmt.Printf("  - %s\n", comando.descripcion)
		fmt.Println()
	}
	return nil
}

func comandoExit(cfg *config, rest ...string) error {
	fmt.Println("Saliendo de MERP...")
	os.Exit(0)
	return nil
}
