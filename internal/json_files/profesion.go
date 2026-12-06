package jsonfiles

type TablaDeProfesiones struct {
	Guerrero struct {
		Nombre                  string   `json:"nombre"`
		CaracteristicaPrincipal string   `json:"caracteristica_principal"`
		Dominios                []string `json:"dominios"`
		EligeDominio            bool     `json:"elige_dominio"`
		BonificacionesPorNivel  []struct {
			Bono    int      `json:"bono"`
			AplicaA []string `json:"aplica_a"`
		} `json:"bonificaciones_por_nivel"`
	} `json:"guerrero"`
	Explorador struct {
		Nombre                  string   `json:"nombre"`
		CaracteristicaPrincipal string   `json:"caracteristica_principal"`
		Dominios                []string `json:"dominios"`
		EligeDominio            bool     `json:"elige_dominio"`
		BonificacionesPorNivel  []struct {
			Bono    int      `json:"bono"`
			AplicaA []string `json:"aplica_a"`
		} `json:"bonificaciones_por_nivel"`
	} `json:"explorador"`
	Mago struct {
		Nombre                  string   `json:"nombre"`
		CaracteristicaPrincipal string   `json:"caracteristica_principal"`
		Dominios                []string `json:"dominios"`
		EligeDominio            bool     `json:"elige_dominio"`
		BonificacionesPorNivel  []struct {
			Bono    int      `json:"bono"`
			AplicaA []string `json:"aplica_a"`
		} `json:"bonificaciones_por_nivel"`
	} `json:"mago"`
	Animista struct {
		Nombre                  string   `json:"nombre"`
		CaracteristicaPrincipal string   `json:"caracteristica_principal"`
		Dominios                []string `json:"dominios"`
		EligeDominio            bool     `json:"elige_dominio"`
		BonificacionesPorNivel  []struct {
			Bono    int      `json:"bono"`
			AplicaA []string `json:"aplica_a"`
		} `json:"bonificaciones_por_nivel"`
	} `json:"animista"`
	Montaraz struct {
		Nombre                  string   `json:"nombre"`
		CaracteristicaPrincipal string   `json:"caracteristica_principal"`
		Dominios                []string `json:"dominios"`
		EligeDominio            bool     `json:"elige_dominio"`
		BonificacionesPorNivel  []struct {
			Bono    int      `json:"bono"`
			AplicaA []string `json:"aplica_a"`
		} `json:"bonificaciones_por_nivel"`
	} `json:"montaraz"`
	Bardo struct {
		Nombre                  string   `json:"nombre"`
		CaracteristicaPrincipal string   `json:"caracteristica_principal"`
		Dominios                []string `json:"dominios"`
		EligeDominio            bool     `json:"elige_dominio"`
		BonificacionesPorNivel  []struct {
			Bono    int      `json:"bono"`
			AplicaA []string `json:"aplica_a"`
		} `json:"bonificaciones_por_nivel"`
	} `json:"bardo"`
}
