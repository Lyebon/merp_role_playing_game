package manual

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	Merp "github.com/lyebon/merp_role_playing_game/internal/manual/merp_manual_struct"
)

func CargadorRaza() (map[string]Merp.EstructuraBasica, error) {
	glosarioRaza := map[string]Merp.EstructuraBasica{}

	infoCargada, err := lector[Merp.TiposRaza]("raza.json")
	if err != nil {
		return glosarioRaza, err
	}
	glosarioRaza["enano"] = infoCargada.Enano
	glosarioRaza["umli"] = infoCargada.Umly
	glosarioRaza["noldor"] = infoCargada.Noldor
	glosarioRaza["sindar"] = infoCargada.Sindar
	glosarioRaza["silvano"] = infoCargada.Silvano
	glosarioRaza["medio_elfo"] = infoCargada.MedioElfo
	glosarioRaza["hobbit"] = infoCargada.Hobbit
	glosarioRaza["orco"] = infoCargada.Orco
	glosarioRaza["uruk_hai"] = infoCargada.UrukHai
	glosarioRaza["medio_orco"] = infoCargada.MedioOrco
	glosarioRaza["troll"] = infoCargada.Troll
	glosarioRaza["olog_hai"] = infoCargada.OlogHai
	glosarioRaza["medio_troll"] = infoCargada.MedioTroll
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

	file, err := os.Open(home)
	if err != nil {
		return glosario, fmt.Errorf("File not found %v", err)
	}
	defer file.Close()

	decode := json.NewDecoder(file)
	err = decode.Decode(&glosario)
	if err != nil {
		return glosario, fmt.Errorf("File not decode %v", err)
	}

	return glosario, err
}
