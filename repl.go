package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliComando struct {
	nombre      string
	descripcion string
	callback    func(*config, ...string) error
}

func repl(cfg *config) error {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("MERP > ")
		scanner.Scan()
		err := scanner.Err()
		if err != nil {
			return err
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		nombreComando := words[0]
		rest := ""
		if len(words) > 1 {
			rest = words[1]
		}

		comando, existe := cfg.listaComandosRepl[nombreComando]
		if existe {
			err := comando.callback(cfg, rest)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}

		fmt.Println("Comando desconocido")
	}
}

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	words := strings.Fields(lower)
	return words
}

func getComandosRepl() map[string]cliComando {
	return map[string]cliComando{
		"ayuda": {
			nombre:      "ayuda",
			descripcion: "Muestra todos los comandos disponibles y sus funcionalidades.",
			callback:    comandoAyudaRepl,
		},
		"exit": {
			nombre:      "exit",
			descripcion: "Cierra el programa.",
			callback:    comandoExit,
		},
		"nuevo": {
			nombre:      "nuevo",
			descripcion: "Inicia el proceso de creacion de personajes:\n    Acepta el nombre del personaje para iniciar.",
			callback:    comandoNuevo,
		},
	}
}
