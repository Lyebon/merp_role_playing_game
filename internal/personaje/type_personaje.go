package personaje

type Character struct {
	Name            string
	Level           int
	Race            string
	Profession      string
	Description     map[string]string
	Characteristics []Characteristics
	Habilities      []Habilities
	Magics          []Magics
	Lenguages       []Lenguages
	History         []History
	Inventory       Inventory //embedded struct
}
