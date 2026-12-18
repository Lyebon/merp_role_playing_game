package manual

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	Merp "github.com/lyebon/merp_role_playing_game/internal/manual/merp_manual_struct"
)

func CargadorRaza() (Merp.TiposRaza, error) {
	infoCargada, err := lector[Merp.TiposRaza]("raza.json")
	if err != nil {
		return Merp.TiposRaza{}, err
	}
	return infoCargada, nil
}

func CargadorProfesion() (Merp.Profesiones, error) {
	infoCargada, err := lector[Merp.Profesiones]("profesion.json")
	if err != nil {
		return Merp.Profesiones{}, err
	}
	return infoCargada, nil
}

func getRuleFilePath(file string) (string, error) {
	home, err := filepath.Abs("./internal/manual/recursos")
	if err != nil {
		return "", err
	}
	fullPath := filepath.Join(home, file)
	return fullPath, nil
}

func lector[T any](path string) (T, error) {
	var glosario T
	home, err := getRuleFilePath(path)
	if err != nil {
		return glosario, fmt.Errorf("error: archivo no encontrado %v", err)
	}

	file, err := os.Open(home)
	if err != nil {
		return glosario, fmt.Errorf("error: archivo no encontrado %v", err)
	}
	defer file.Close()

	decode := json.NewDecoder(file)
	err = decode.Decode(&glosario)
	if err != nil {
		return glosario, fmt.Errorf("error: archivo no decodificado %v", err)
	}

	return glosario, err
}
