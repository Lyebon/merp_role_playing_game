package main

import "fmt"

func comandoAyuda(cfg *config, inputComando ...string) error {
	fmt.Println("Esta es la lista de comandos:")
	for _, comando := range cfg.listaComandos {
		fmt.Printf("  %s\n", comando.nombre)
		fmt.Printf("  %s\n", comando.descripcion)
	}
	return nil
}
