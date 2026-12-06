package jsonfiles

type TablaDeRazas struct {
	TiradaRaza []struct {
		Min  int    `json:"min"`
		Max  int    `json:"max"`
		Raza string `json:"raza"`
	} `json:"tirada_raza"`
	TiradaCulturaHumana []struct {
		Min     int    `json:"min"`
		Max     int    `json:"max"`
		Cultura string `json:"cultura"`
	} `json:"tirada_cultura_humana"`
}
