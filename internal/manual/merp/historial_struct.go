package merp

type CapacidadesEspeciales struct {
	Min         int    `json:"min"`
	Max         int    `json:"max"`
	ID          string `json:"id"`
	Descripcion string `json:"descripcion"`
	Efecto      struct {
		Bonificacion int      `json:"bonificacion"`
		AplicaA      []string `json:"aplica_a"`
	} `json:"efecto"`
}

type ObjetosEspeciales struct {
	Min         int    `json:"min"`
	Max         int    `json:"max"`
	ID          string `json:"id"`
	Descripcion string `json:"descripcion"`
	Efecto      struct {
		Opciones []struct {
			Tipo              string `json:"tipo"`
			Bonificacion      int    `json:"bonificacion,omitempty"`
			SortilegiosPorDia int    `json:"sortilegios_por_dia,omitempty"`
		} `json:"opciones"`
	} `json:"efecto"`
}

type OpcionMonetaria struct {
	Min        int `json:"min"`
	Max        int `json:"max"`
	MonedasOro int `json:"monedas_oro"`
}

type TablaHistorial struct {
	GradosHabilidadesNoProfesionales struct {
		HabilidadPrimaria   int `json:"habilidad_primaria"`
		HabilidadSecundaria int `json:"habilidad_secundaria"`
	} `json:"grados_habilidades_no_profesionales"`
	IncrementoCaracteristicas struct {
		CaracteristicasUna  int `json:"caracteristicas_una"`
		CaracteristicasTres int `json:"caracteristicas_tres"`
	} `json:"incremento_caracteristicas"`
	Idiomas struct {
		IdiomasNuevos int `json:"idiomas_nuevos"`
		GradoMaximo   int `json:"grado_maximo"`
	} `json:"idiomas"`
	CapacidadesEsp []CapacidadesEspeciales `json:"capacidades_especiales"`
	ObjetosEsp     []ObjetosEspeciales     `json:"objetos_especiales"`
	OpcMonetaria   []OpcionMonetaria       `json:"opcion_monetaria"`
}
