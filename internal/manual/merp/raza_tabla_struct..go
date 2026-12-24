package merp

type TablaSeleccion struct {
	Min  int    `json:"min"`
	Max  int    `json:"max"`
	Raza string `json:"raza"`
}

type TablaRaza struct {
	TiradaRaza          []TablaSeleccion `json:"tirada_raza"`
	TiradaCulturaHumana []TablaSeleccion `json:"tirada_cultura_humana"`
}
