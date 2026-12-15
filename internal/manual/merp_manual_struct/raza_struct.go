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

type EstructuraBasica struct {
	Caracteristicas          `json:"caracteristicas"`
	TiradasResistencia       `json:"tiradas_resistencia"`
	Habilidades              map[string]int `json:"habilidades"`
	ProbListaSortilegios     int            `json:"prob_lista_sortilegios"`
	GradosAdicionalesIdiomas int            `json:"grados_adicionales_idiomas"`
	PuntosHistorial          int            `json:"puntos_historial"`
	Idiomas                  map[string]int `json:"idiomas"`
}

type TiposRaza struct {
	Enano      EstructuraBasica `json:"enano"`
	Umly       EstructuraBasica `json:"umly"`
	Noldor     EstructuraBasica `json:"noldor"`
	Sindar     EstructuraBasica `json:"sindar"`
	Silvano    EstructuraBasica `json:"silvano"`
	MedioElfo  EstructuraBasica `json:"medio_elfo"`
	Hobbit     EstructuraBasica `json:"hobbit"`
	Humano     SubRazaHumano    `json:"humano"`
	Orco       EstructuraBasica `json:"orco"`
	UrukHai    EstructuraBasica `json:"uruk_hai"`
	MedioOrco  EstructuraBasica `json:"medio_orco"`
	Troll      EstructuraBasica `json:"troll"`
	OlogHai    EstructuraBasica `json:"olog_hai"`
	MedioTroll EstructuraBasica `json:"medio_troll"`
}

type SubRazaHumano struct {
	Beornida           EstructuraBasica `json:"beornida"`
	NumeroneanoNegro   EstructuraBasica `json:"numenoreano_negro"`
	Corsario           EstructuraBasica `json:"corsario"`
	Dorwinadan         EstructuraBasica `json:"dorwinadan"`
	Dunadan            EstructuraBasica `json:"dunadan"`
	Dunlendino         EstructuraBasica `json:"dunlendino"`
	HombreDelEste      EstructuraBasica `json:"hombre_del_este"`
	Haradan            EstructuraBasica `json:"haradan"`
	Lossadan           EstructuraBasica `json:"lossadan"`
	Rohir              EstructuraBasica `json:"rohir"`
	Campesino          EstructuraBasica `json:"campesino"`
	Burgues            EstructuraBasica `json:"burgues"`
	Variag             EstructuraBasica `json:"variag"`
	HombreDeLosBosques EstructuraBasica `json:"hombre_de_los_bosques"`
	Wose               EstructuraBasica `json:"wose"`
}
