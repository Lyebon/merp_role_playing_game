package jsonfiles

type TablaDeIdiomasRaza struct {
	Corsario struct {
		Adunaico  int `json:"adunaico"`
		Oestron   int `json:"oestron"`
		Haradaico int `json:"haradaico"`
	} `json:"corsario"`
	Dunadan struct {
		Adunaico int `json:"adunaico"`
		Oestron  int `json:"oestron"`
		Sindarin int `json:"sindarin"`
		Quenya   int `json:"quenya"`
	} `json:"dunadan"`
	ElfoNoldor struct {
		Quenya   int `json:"quenya"`
		Oestron  int `json:"oestron"`
		Sindarin int `json:"sindarin"`
		Adunaico int `json:"adunaico"`
	} `json:"elfo_noldor"`
	NumenoreanoNegro struct {
		Adunaico  int `json:"adunaico"`
		Haradaico int `json:"haradaico"`
		Oestron   int `json:"oestron"`
	} `json:"numenoreano_negro"`
	Haradan struct {
		Haradaico int `json:"haradaico"`
		Oestron   int `json:"oestron"`
		Apysaico  int `json:"apysaico"`
	} `json:"haradan"`
	Beornida struct {
		Atliduk  int `json:"atliduk"`
		Waildyth int `json:"waildyth"`
		Nahaiduk int `json:"nahaiduk"`
		Oestron  int `json:"oestron"`
	} `json:"beornida"`
	MedioOrco struct {
		Oestron     int `json:"oestron"`
		Orco        int `json:"orco"`
		LenguaNegra int `json:"lengua_negra"`
	} `json:"medio_orco"`
	MedioTroll struct {
		LenguaNegra int `json:"lengua_negra"`
		Oestron     int `json:"oestron"`
	} `json:"medio_troll"`
	OlogHai struct {
		LenguaNegra int `json:"lengua_negra"`
		Oestron     int `json:"oestron"`
	} `json:"olog_hai"`
	UrukHai struct {
		LenguaNegra int `json:"lengua_negra"`
		Oestron     int `json:"oestron"`
		Orco        int `json:"orco"`
	} `json:"uruk_hai"`
	Dunlendino struct {
		Dunael  int `json:"dunael"`
		Oestron int `json:"oestron"`
	} `json:"dunlendino"`
	Rohir struct {
		Rohirrico int `json:"rohirrico"`
		Oestron   int `json:"oestron"`
		Dunael    int `json:"dunael"`
	} `json:"rohir"`
	Wose struct {
		Pukael  int `json:"pukael"`
		Dunael  int `json:"dunael"`
		Oestron int `json:"oestron"`
	} `json:"wose"`
	Variag struct {
		Varadja   int `json:"varadja"`
		Haradaico int `json:"haradaico"`
		Oestron   int `json:"oestron"`
	} `json:"variag"`
	Enano struct {
		Khuzdul  int `json:"khuzdul"`
		Oestron  int `json:"oestron"`
		Sindarin int `json:"sindarin"`
	} `json:"enano"`
	Umli struct {
		Umitico int `json:"umitico"`
		Labba   int `json:"labba"`
		Oestron int `json:"oestron"`
		Khuzdul int `json:"khuzdul"`
	} `json:"umli"`
	Hobbit struct {
		Kuduk   int `json:"kuduk"`
		Oestron int `json:"oestron"`
	} `json:"hobbit"`
	Lossadan struct {
		Labba    int `json:"labba"`
		Oestron  int `json:"oestron"`
		Sindarin int `json:"sindarin"`
	} `json:"lossadan"`
	Dorwinadan struct {
		Logathig int `json:"logathig"`
		Oestron  int `json:"oestron"`
	} `json:"dorwinadan"`
	HombreDelEste struct {
		Logathig int `json:"logathig"`
		Oestron  int `json:"oestron"`
	} `json:"hombre_del_este"`
	HombreDeLosBosques struct {
		Nahaiduk int `json:"nahaiduk"`
		Oestron  int `json:"oestron"`
		Sindarin int `json:"sindarin"`
	} `json:"hombre_de_los_bosques"`
	Orco struct {
		Orco    int `json:"orco"`
		Oestron int `json:"oestron"`
	} `json:"orco"`
	Burgues struct {
		Oestron int `json:"oestron"`
	} `json:"burgues"`
	Campesino struct {
		Oestron int `json:"oestron"`
	} `json:"campesino"`
	ElfoSilvano struct {
		Silvano  int `json:"silvano"`
		Sindarin int `json:"sindarin"`
		Oestron  int `json:"oestron"`
		Quenya   int `json:"quenya"`
	} `json:"elfo_silvano"`
	ElfoSindar struct {
		Sindarin int `json:"sindarin"`
		Oestron  int `json:"oestron"`
		Silvano  int `json:"silvano"`
		Quenya   int `json:"quenya"`
	} `json:"elfo_sindar"`
	MedioElfo struct {
		Oestron  int `json:"oestron"`
		Sindarin int `json:"sindarin"`
		Quenya   int `json:"quenya"`
	} `json:"medio_elfo"`
	Troll struct {
		Oestron int `json:"oestron"`
	} `json:"troll"`
}
