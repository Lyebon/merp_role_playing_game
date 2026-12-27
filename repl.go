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

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		nombreComando := words[0]
		inputComando := ""
		if len(words) > 1 {
			inputComando = words[1]
		}

		comando, existe := cfg.listaComandos[nombreComando]
		if existe {
			err := comando.callback(cfg, inputComando)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}

		fmt.Println("Unknown command")

	}
}

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	words := strings.Fields(lower)
	return words
}

func getComandos() map[string]cliComando {
	return map[string]cliComando{
		"ayuda": {
			nombre:      "ayuda",
			descripcion: "Muestra todos los comandos disponibles y sus funcionalidades",
			callback:    comandoAyuda,
		},
	}
}
