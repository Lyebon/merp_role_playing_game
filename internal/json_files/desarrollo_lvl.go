package jsonfiles

type TablaDeDesarrolloLVL struct {
	Guerrero struct {
		MovimientoManiobra     int `json:"movimiento_maniobra"`
		HabilidadesArmas       int `json:"habilidades_armas"`
		HabilidadesGenerales   int `json:"habilidades_generales"`
		HabilidadesSubterfugio int `json:"habilidades_subterfugio"`
		DesarrolloFisico       int `json:"desarrollo_fisico"`
	} `json:"guerrero"`
	Mago struct {
		HabilidadesGenerales int `json:"habilidades_generales"`
		HabilidadesMagicas   int `json:"habilidades_magicas"`
		DesarrolloFisico     int `json:"desarrollo_fisico"`
		Idiomas              int `json:"idiomas"`
		ListasSortilegio     int `json:"listas_sortilegio"`
	} `json:"mago"`
	Animista struct {
		MovimientoManiobra     int `json:"movimiento_maniobra"`
		HabilidadesArmas       int `json:"habilidades_armas"`
		HabilidadesGenerales   int `json:"habilidades_generales"`
		HabilidadesSubterfugio int `json:"habilidades_subterfugio"`
		HabilidadesMagicas     int `json:"habilidades_magicas"`
		DesarrolloFisico       int `json:"desarrollo_fisico"`
		Idiomas                int `json:"idiomas"`
		ListasSortilegio       int `json:"listas_sortilegio"`
	} `json:"animista"`
	Explorador struct {
		MovimientoManiobra     int `json:"movimiento_maniobra"`
		HabilidadesArmas       int `json:"habilidades_armas"`
		HabilidadesGenerales   int `json:"habilidades_generales"`
		HabilidadesSubterfugio int `json:"habilidades_subterfugio"`
		DesarrolloFisico       int `json:"desarrollo_fisico"`
		Idiomas                int `json:"idiomas"`
	} `json:"explorador"`
	Montaraz struct {
		MovimientoManiobra     int `json:"movimiento_maniobra"`
		HabilidadesArmas       int `json:"habilidades_armas"`
		HabilidadesGenerales   int `json:"habilidades_generales"`
		HabilidadesSubterfugio int `json:"habilidades_subterfugio"`
		DesarrolloFisico       int `json:"desarrollo_fisico"`
		Idiomas                int `json:"idiomas"`
		ListasSortilegio       int `json:"listas_sortilegio"`
	} `json:"montaraz"`
	Bardo struct {
		HabilidadesArmas       int `json:"habilidades_armas"`
		HabilidadesGenerales   int `json:"habilidades_generales"`
		HabilidadesSubterfugio int `json:"habilidades_subterfugio"`
		HabilidadesMagicas     int `json:"habilidades_magicas"`
		DesarrolloFisico       int `json:"desarrollo_fisico"`
		Idiomas                int `json:"idiomas"`
		ListasSortilegio       int `json:"listas_sortilegio"`
	} `json:"bardo"`
}
