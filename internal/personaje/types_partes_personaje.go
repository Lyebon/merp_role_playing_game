package personaje

type Characteristics struct {
	CharName  string
	Roll      int
	RaceBonus int
}

type Habilities struct {
	HabCategory       string
	HabName           string
	HabCharacteristic string
	HabPoints         int
	HabBonusLevel     int
}

type Magics struct {
	MagicListName string
	MagicType     string
	MagicName     map[string]string
}

type Lenguages struct {
	LanguageName string
	SpeackLevel  int
}

type History struct {
	HistName        string
	HistDescription string
}
