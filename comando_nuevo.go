package main

import (
	"bufio"
	"fmt"
	"os"
)

func comandoNuevo(cfg *config, inputComando ...string) error {
	fmt.Printf("\nIniciando la creacio de %v:\n", inputComando[0])
	scannerNuevo := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("MERP-Nuevo > ")
		scannerNuevo.Scan()
		err := scannerNuevo.Err()
		if err != nil {
			return err
		}

		words := cleanInput(scannerNuevo.Text())
		if len(words) < 1 {
			continue
		}

		nombreComando := words[0]
		if nombreComando == "cancel" {
			break
		}

		rest := ""
		if len(words) > 1 {
			rest = words[1]
		}

		comando, existe := cfg.listaComandosNuevo[nombreComando]
		if existe {
			err := comando.callback(cfg, rest)
			if err != nil {
				return err
			}
			continue
		}

		fmt.Println("Comando desconocido")
	}
	return nil
}

func getComandosNuevo() map[string]cliComando {
	return map[string]cliComando{
		"ayuda": {
			nombre:      "ayuda",
			descripcion: "Muestra todos los comandos disponibles y sus funcionalidades.",
			callback:    comandoAyudaNuevo,
		},
		"exit": {
			nombre:      "exit",
			descripcion: "Cierra el programa.",
			callback:    comandoExit,
		},
		"nombre": {
			nombre:      "nombre",
			descripcion: "Modifica el nombre del personaje que esta creandose.",
			callback:    comandoNombre,
		},
		"raza": {
			nombre:      "raza",
			descripcion: "Muestra la lista de razas disponiles y selecciona con el indice numeral.",
			callback:    comandoRaza,
		},
		"cancel": {
			nombre:      "cancel",
			descripcion: "Cierra el proceso de creacion de personajes sin guardar el progreso.",
			callback:    comandoCancel,
		},
	}
}

func comandoCancel(cfg *config, rest ...string) error {
	return nil
}
