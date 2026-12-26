package merp

type CapacidadesEspeciales struct {
	Min         int            `json:"min"`
	Max         int            `json:"max"`
	ID          string         `json:"id"`
	Descripcion string         `json:"descripcion"`
	Efecto      map[string]any `json:"efecto"`
}

type ObjetosEspeciales struct {
	Min         int            `json:"min"`
	Max         int            `json:"max"`
	ID          string         `json:"id"`
	Descripcion string         `json:"descripcion"`
	Efecto      map[string]any `json:"efecto"`
}

type OpcionMonetaria struct {
	Min        int `json:"min"`
	Max        int `json:"max"`
	MonedasOro int `json:"monedas_oro"`
}

type GradosHabNoProf struct {
	HabilidadPrimaria   int `json:"habilidad_primaria"`
	HabilidadSecundaria int `json:"habilidad_secundaria"`
}

type IncCaract struct {
	CaracteristicasUna  int `json:"caracteristicas_una"`
	CaracteristicasTres int `json:"caracteristicas_tres"`
}

type TablaHistorial struct {
	GradosHabilidadesNoProfesionales GradosHabNoProf `json:"grados_habilidades_no_profesionales"`
	IncrementoCaracteristicas        IncCaract       `json:"incremento_caracteristicas"`
	Idiomas                          struct {
		IdiomasNuevos int `json:"idiomas_nuevos"`
		GradoMaximo   int `json:"grado_maximo"`
	} `json:"idiomas"`
	CapacidadesEsp []CapacidadesEspeciales `json:"capacidades_especiales"`
	ObjetosEsp     []ObjetosEspeciales     `json:"objetos_especiales"`
	OpcMonetaria   []OpcionMonetaria       `json:"opcion_monetaria"`
}
