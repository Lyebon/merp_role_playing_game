package personaje

// A modificar para que sean mas fieles a los campos que se usan en el juego
type Inventory struct {
	weapons []struct {
		weaponName string
		weaponType string
	}
	armors []struct {
		armorName string
		armorType string
	}
	items []struct {
		itemName string
		itemType string
	}
}
