package jsonfiles

type TablaDeHistorial struct {
	GradosHabilidadesNoProfesionales struct {
		Regla    string `json:"regla"`
		Opciones []struct {
			Habilidad string `json:"habilidad"`
			Grados    int    `json:"grados"`
		} `json:"opciones"`
	} `json:"grados_habilidades_no_profesionales"`
	IncrementoCaracteristicas struct {
		Regla    string `json:"regla"`
		Opciones []struct {
			Caracteristicas   int `json:"caracteristicas"`
			IncrementoCadaUna int `json:"incremento_cada_una"`
		} `json:"opciones"`
	} `json:"incremento_caracteristicas"`
	Idiomas struct {
		IdiomasNuevos int `json:"idiomas_nuevos"`
		GradoMaximo   int `json:"grado_maximo"`
	} `json:"idiomas"`
	CapacidadesEspeciales struct {
		Dado   string `json:"dado"`
		Rangos []struct {
			Min         int    `json:"min"`
			Max         int    `json:"max"`
			ID          string `json:"id"`
			Descripcion string `json:"descripcion"`
			Efecto      struct {
				Bonificacion int      `json:"bonificacion"`
				AplicaA      []string `json:"aplica_a"`
			} `json:"efecto"`
		} `json:"rangos"`
	} `json:"capacidades_especiales"`
	ObjetosEspeciales struct {
		Dado   string `json:"dado"`
		Rangos []struct {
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
		} `json:"rangos"`
		Nota             string `json:"nota"`
		AcumulableMaximo int    `json:"acumulable_maximo"`
	} `json:"objetos_especiales"`
	OpcionMonetaria struct {
		Dado   string `json:"dado"`
		Moneda string `json:"moneda"`
		Rangos []struct {
			Min        int `json:"min"`
			Max        int `json:"max"`
			MonedasOro int `json:"monedas_oro"`
		} `json:"rangos"`
	} `json:"opcion_monetaria"`
	NotaTexto string `json:"nota_texto"`
}
