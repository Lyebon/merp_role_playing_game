package merp

type TablaBonifCar struct {
	BonifCarRange []BonifCarRange `json:"rangos"`
}

type BonifCarRange struct {
	Min          int `json:"min"`
	Max          int `json:"max"`
	Bonificacion int `json:"bonificacion"`
	PuntosPoder  int `json:"puntos_poder"`
}
