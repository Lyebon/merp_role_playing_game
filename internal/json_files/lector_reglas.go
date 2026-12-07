package jsonfiles

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func getRuleFilePath(file string) (string, error) {
	home, err := filepath.Abs("./internal/json_files/character_rules")
	if err != nil {
		return "", err
	}
	fullPath := filepath.Join(home, file)
	return fullPath, nil
}

func Lector[T any](path string) (T, error) {
	var reglas T
	home, err := getRuleFilePath(path)

	file, err := os.Open(home)
	if err != nil {
		return reglas, fmt.Errorf("File not found %v", err)
	}
	defer file.Close()

	decode := json.NewDecoder(file)
	err = decode.Decode(&reglas)
	if err != nil {
		return reglas, fmt.Errorf("File not decode %v", err)
	}

	return reglas, err
}
