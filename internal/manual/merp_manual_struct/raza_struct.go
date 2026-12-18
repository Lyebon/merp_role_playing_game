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

type Habilidades struct {
	SinArmadura          int `json:"sin_armadura"`
	Cuero                int `json:"cuero"`
	CueroEndurecido      int `json:"cuero_endurecido"`
	CotaDeMalla          int `json:"cota_de_malla"`
	Coraza               int `json:"coraza"`
	DeFilo               int `json:"de_filo"`
	Contundentes         int `json:"contundentes"`
	A2Manos              int `json:"a_2_manos"`
	Arrojadizas          int `json:"arrojadizas"`
	Proyectiles          int `json:"proyectiles"`
	ArmasDeAsta          int `json:"armas_de_asta"`
	Montar               int `json:"montar"`
	Trepar               int `json:"trepar"`
	Nadar                int `json:"nadar"`
	Rastrear             int `json:"rastrear"`
	Emboscar             int `json:"emboscar"`
	AcecharEsconder      int `json:"acechar_esconder"`
	AbrirCerraduras      int `json:"abrir_cerraduras"`
	DesactivarTrampas    int `json:"desactivar_trampas"`
	LeerRunas            int `json:"leer_runas"`
	UsarObjetos          int `json:"usar_objetos"`
	SortilegiosDirigidos int `json:"sortilegios_dirigidos"`
	Percepcion           int `json:"percepcion"`
	DesarrolloFisico     int `json:"desarrollo_fisico"`
}

type Idiomas struct {
	Adunaico    int `json:"adunaico"`
	Apysaico    int `json:"apysaico"`
	Atliduk     int `json:"atliduk"`
	Dunael      int `json:"dunael"`
	Haradaico   int `json:"haradaico"`
	Khuzdul     int `json:"khuzdul"`
	Kuduk       int `json:"kuduk"`
	Labba       int `json:"labba"`
	LenguaNegra int `json:"lengua_negra"`
	Logathig    int `json:"logathig"`
	Nahaiduk    int `json:"nahaiduk"`
	Oestron     int `json:"oestron"`
	Orco        int `json:"orco"`
	Pukael      int `json:"pukael"`
	Quenya      int `json:"quenya"`
	Rohirrico   int `json:"rohirrico"`
	Silvano     int `json:"silvano"`
	Sindarin    int `json:"sindarin"`
	Umitico     int `json:"umitico"`
	Varadja     int `json:"varadja"`
	Waildyth    int `json:"waildyth"`
}

type EstructuraBasicaRaza struct {
	Caracteristicas          `json:"caracteristicas"`
	TiradasResistencia       `json:"tiradas_resistencia"`
	Habilidades              `json:"habilidades"`
	ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
	GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
	PuntosHistorial          int `json:"puntos_historial"`
	Idiomas                  `json:"idiomas"`
}

type TiposRaza struct {
	Enano      EstructuraBasicaRaza `json:"enano"`
	Umli       EstructuraBasicaRaza `json:"umli"`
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
