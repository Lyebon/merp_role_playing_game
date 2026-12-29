package main

import (
	"fmt"
)

func comandoRaza(cfg *config, rest ...string) error {
	if rest[0] == "" {
		fmt.Printf(`
La lista de razas es:
  1.  Enano
  2.  Umli
  3.  Noldor
  4.  Sindar
  5.  Silvano
  6.  Medio Elfo
  7.  Hobbit
  8.  Wose
  10. Humanos (mas detalle en humanos)
  11. Random
`)
		return nil
	}

	return nil
}
