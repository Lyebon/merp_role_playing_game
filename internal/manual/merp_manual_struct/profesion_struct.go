package merp

type Profesiones struct {
	Guerrero   EstructuraBasicaProfesion `json:"guerrero"`
	Explorador EstructuraBasicaProfesion `json:"explorador"`
	Montaraz   EstructuraBasicaProfesion `json:"montaraz"`
	Mago       EstructuraBasicaProfesion `json:"mago"`
	Animiste   EstructuraBasicaProfesion `json:"animista"`
	Bardo      EstructuraBasicaProfesion `json:"bardo"`
}
type BonificadorNivel struct {
	MovimientoManiobra     int `json:"movimiento_maniobra"`
	HabilidadesArmas       int `json:"habilidades_armas"`
	HabilidadesGenerales   int `json:"habilidades_generales"`
	HabilidadesSubterfugio int `json:"habilidades_subterfugio"`
	HabilidadesMagicas     int `json:"habilidades_magicas"`
	LeerRunas              int `json:"leer_runas"`
	UsarObjetos            int `json:"usar_objetos"`
	SortilegiosDirigidos   int `json:"sortilegios_dirigidos"`
	SortilegiosBase        int `json:"sortilegios_base"`
	AcecharEsconder        int `json:"acechar_esconder"`
	Percepcion             int `json:"percepcion"`
	DesarrolloFisico       int `json:"desarrollo_fisico"`
	Idiomas                int `json:"idiomas"`
	ListasSortilegio       int `json:"listas_sortilegio"`
}

type DominioMagico struct {
	Esencia      bool `json:"esencia"`
	Canalizacion bool `json:"canalizacion"`
}
type EstructuraBasicaProfesion struct {
	CaracteristicaPrincipal string `json:"caracteristica_principal"`
	DominioMagico           `json:"dominios"`
	EligeDominio            bool             `json:"elige_dominio"`
	BonificacionesPorNivel  BonificadorNivel `json:"bonificaciones_por_nivel"`
	SubidaNivel             BonificadorNivel `json:"subida_nivel"`
}
