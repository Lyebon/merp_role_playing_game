package merp

type Caracteristicas struct {
	Fue  int `json:"fue"`
	Agi  int `json:"agi"`
	Con  int `json:"con"`
	Inte int `json:"inte"`
	Intu int `json:"intu"`
	Pre  int `json:"pre"`
}

type TiradasResistencia struct {
	Esencia      int `json:"esencia"`
	Canalizacion int `json:"canalizacion"`
	Veneno       int `json:"veneno"`
	Enfermedad   int `json:"enfermedad"`
}

type EstructuraBasicaRaza struct {
	Caracteristicas          `json:"caracteristicas"`
	TiradasResistencia       `json:"tiradas_resistencia"`
	Habilidades              map[string]int `json:"habilidades"`
	ProbListaSortilegios     int            `json:"prob_lista_sortilegios"`
	GradosAdicionalesIdiomas int            `json:"grados_adicionales_idiomas"`
	PuntosHistorial          int            `json:"puntos_historial"`
	Idiomas                  map[string]int `json:"idiomas"`
}

type TiposRaza struct {
	Enano      EstructuraBasicaRaza `json:"enano"`
	Umly       EstructuraBasicaRaza `json:"umly"`
	Noldor     EstructuraBasicaRaza `json:"noldor"`
	Sindar     EstructuraBasicaRaza `json:"sindar"`
	Silvano    EstructuraBasicaRaza `json:"silvano"`
	MedioElfo  EstructuraBasicaRaza `json:"medio_elfo"`
	Hobbit     EstructuraBasicaRaza `json:"hobbit"`
	Humano     SubRazaHumano        `json:"humano"`
	Orco       EstructuraBasicaRaza `json:"orco"`
	UrukHai    EstructuraBasicaRaza `json:"uruk_hai"`
	MedioOrco  EstructuraBasicaRaza `json:"medio_orco"`
	Troll      EstructuraBasicaRaza `json:"troll"`
	OlogHai    EstructuraBasicaRaza `json:"olog_hai"`
	MedioTroll EstructuraBasicaRaza `json:"medio_troll"`
}

type SubRazaHumano struct {
	Beornida           EstructuraBasicaRaza `json:"beornida"`
	NumeroneanoNegro   EstructuraBasicaRaza `json:"numenoreano_negro"`
	Corsario           EstructuraBasicaRaza `json:"corsario"`
	Dorwinadan         EstructuraBasicaRaza `json:"dorwinadan"`
	Dunadan            EstructuraBasicaRaza `json:"dunadan"`
	Dunlendino         EstructuraBasicaRaza `json:"dunlendino"`
	HombreDelEste      EstructuraBasicaRaza `json:"hombre_del_este"`
	Haradan            EstructuraBasicaRaza `json:"haradan"`
	Lossadan           EstructuraBasicaRaza `json:"lossadan"`
	Rohir              EstructuraBasicaRaza `json:"rohir"`
	Campesino          EstructuraBasicaRaza `json:"campesino"`
	Burgues            EstructuraBasicaRaza `json:"burgues"`
	Variag             EstructuraBasicaRaza `json:"variag"`
	HombreDeLosBosques EstructuraBasicaRaza `json:"hombre_de_los_bosques"`
	Wose               EstructuraBasicaRaza `json:"wose"`
}
