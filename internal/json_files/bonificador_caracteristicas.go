package jsonfiles

type TablaDeBonificadorCar struct {
	Rangos []struct {
		Min          int `json:"min"`
		Max          int `json:"max"`
		Bonificacion int `json:"bonificacion"`
		PuntosPoder  int `json:"puntos_poder"`
	} `json:"rangos"`
}
