package manual

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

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
		return glosario, fmt.Errorf("error: direccion no encontrado %w", err)
	}

	file, err := os.Open(home)
	if err != nil {
		return glosario, fmt.Errorf("error: archivo no encontrado %w", err)
	}
	defer file.Close()

	decode := json.NewDecoder(file)
	decode.DisallowUnknownFields()
	err = decode.Decode(&glosario)
	if err != nil {
		return glosario, fmt.Errorf("error: archivo no decodificado %w", err)
	}

	return glosario, err
}
