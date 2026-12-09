package reglas

type TablaDeRazas struct {
	TiradaRaza          []RangoRaza   `json:"tirada_raza"`
	TiradaCulturaHumana []RangoHumano `json:"tirada_cultura_humana"`
}

type RangoRaza struct {
	Min  int    `json:"min"`
	Max  int    `json:"max"`
	Raza string `json:"raza"`
}

type RangoHumano struct {
	Min     int    `json:"min"`
	Max     int    `json:"max"`
	Cultura string `json:"cultura"`
}
