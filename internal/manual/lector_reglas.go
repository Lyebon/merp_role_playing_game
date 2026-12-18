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
