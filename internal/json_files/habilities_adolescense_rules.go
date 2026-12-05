package json_reader

type Adolescense struct {
	Razas struct {
		Enano struct {
			Habilidades struct {
				SinArmadura       int `json:"sin_armadura"`
				CueroEndurecido   int `json:"cuero_endurecido"`
				CotaDeMalla       int `json:"cota_de_malla"`
				Contundentes      int `json:"contundentes"`
				Arrojadizas       int `json:"arrojadizas"`
				Trepar            int `json:"trepar"`
				AbrirCerraduras   int `json:"abrir_cerraduras"`
				DesactivarTrampas int `json:"desactivar_trampas"`
				DesarrolloFisico  int `json:"desarrollo_fisico"`
				Percepcion        int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"enano"`
		Umli struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				Contundentes     int `json:"contundentes"`
				A2Manos          int `json:"a_2_manos"`
				Arrojadizas      int `json:"arrojadizas"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"umli"`
		ElfoNoldor struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				DeFilo           int `json:"de_filo"`
				Proyectiles      int `json:"proyectiles"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				LeerRunas        int `json:"leer_runas"`
				UsarObjetos      int `json:"usar_objetos"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"elfo_noldor"`
		ElfoSindar struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				DeFilo           int `json:"de_filo"`
				Proyectiles      int `json:"proyectiles"`
				Trepar           int `json:"trepar"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				LeerRunas        int `json:"leer_runas"`
				UsarObjetos      int `json:"usar_objetos"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"elfo_sindar"`
		ElfoSilvano struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				DeFilo           int `json:"de_filo"`
				Proyectiles      int `json:"proyectiles"`
				Trepar           int `json:"trepar"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				LeerRunas        int `json:"leer_runas"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"elfo_silvano"`
		MedioElfo struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				DeFilo           int `json:"de_filo"`
				Proyectiles      int `json:"proyectiles"`
				Trepar           int `json:"trepar"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				LeerRunas        int `json:"leer_runas"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"medio_elfo"`
		Hobbit struct {
			Habilidades struct {
				SinArmadura       int `json:"sin_armadura"`
				Arrojadizas       int `json:"arrojadizas"`
				Proyectiles       int `json:"proyectiles"`
				Trepar            int `json:"trepar"`
				AcecharEsconder   int `json:"acechar_esconder"`
				AbrirCerraduras   int `json:"abrir_cerraduras"`
				DesactivarTrampas int `json:"desactivar_trampas"`
				DesarrolloFisico  int `json:"desarrollo_fisico"`
				Percepcion        int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"hobbit"`
		Beornida struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				A2Manos          int `json:"a_2_manos"`
				Arrojadizas      int `json:"arrojadizas"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Trepar           int `json:"trepar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"beornida"`
		NumenoreanoNegro struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				CotaDeMalla      int `json:"cota_de_malla"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				LeerRunas        int `json:"leer_runas"`
				UsarObjetos      int `json:"usar_objetos"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"numenoreano_negro"`
		Corsario struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				Nadar            int `json:"nadar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"corsario"`
		Dorwinadan struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				Contundentes     int `json:"contundentes"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"dorwinadan"`
		Dunadan struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				DeFilo           int `json:"de_filo"`
				A2Manos          int `json:"a_2_manos"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				LeerRunas        int `json:"leer_runas"`
				UsarObjetos      int `json:"usar_objetos"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"dunadan"`
		Dunlendino struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				Contundentes     int `json:"contundentes"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Trepar           int `json:"trepar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"dunlendino"`
		HombreDelEste struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Montar           int `json:"montar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"hombre_del_este"`
		Haradan struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Montar           int `json:"montar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"haradan"`
		Lossadan struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				Arrojadizas      int `json:"arrojadizas"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"lossadan"`
		Rohir struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				DeFilo           int `json:"de_filo"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"rohir"`
		Campesino struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Montar           int `json:"montar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"campesino"`
		Burgues struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				DeFilo           int `json:"de_filo"`
				Proyectiles      int `json:"proyectiles"`
				Nadar            int `json:"nadar"`
				LeerRunas        int `json:"leer_runas"`
				UsarObjetos      int `json:"usar_objetos"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"burgues"`
		Variag struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Montar           int `json:"montar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"variag"`
		HombreDeLosBosques struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Trepar           int `json:"trepar"`
				Nadar            int `json:"nadar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"hombre_de_los_bosques"`
		Wose struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				DeFilo           int `json:"de_filo"`
				Arrojadizas      int `json:"arrojadizas"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Trepar           int `json:"trepar"`
				Nadar            int `json:"nadar"`
				Emboscar         int `json:"emboscar"`
				AcecharEsconder  int `json:"acechar_esconder"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"wose"`
		Orco struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				Contundentes     int `json:"contundentes"`
				Arrojadizas      int `json:"arrojadizas"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Trepar           int `json:"trepar"`
				Emboscar         int `json:"emboscar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"orco"`
		UrukHai struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				DeFilo           int `json:"de_filo"`
				Contundentes     int `json:"contundentes"`
				A2Manos          int `json:"a_2_manos"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				ArmasDeAsta      int `json:"armas_de_asta"`
				Trepar           int `json:"trepar"`
				Montar           int `json:"montar"`
				Emboscar         int `json:"emboscar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"uruk_hai"`
		MedioOrco struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				Contundentes     int `json:"contundentes"`
				Arrojadizas      int `json:"arrojadizas"`
				Proyectiles      int `json:"proyectiles"`
				Trepar           int `json:"trepar"`
				Emboscar         int `json:"emboscar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"medio_orco"`
		Troll struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				A2Manos          int `json:"a_2_manos"`
				Arrojadizas      int `json:"arrojadizas"`
				Trepar           int `json:"trepar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"troll"`
		OlogHai struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				A2Manos          int `json:"a_2_manos"`
				Arrojadizas      int `json:"arrojadizas"`
				Trepar           int `json:"trepar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
				Percepcion       int `json:"percepcion"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"olog_hai"`
		MedioTroll struct {
			Habilidades struct {
				SinArmadura      int `json:"sin_armadura"`
				Cuero            int `json:"cuero"`
				CueroEndurecido  int `json:"cuero_endurecido"`
				CotaDeMalla      int `json:"cota_de_malla"`
				A2Manos          int `json:"a_2_manos"`
				Arrojadizas      int `json:"arrojadizas"`
				Trepar           int `json:"trepar"`
				DesarrolloFisico int `json:"desarrollo_fisico"`
			} `json:"habilidades"`
			ProbListaSortilegios     int `json:"prob_lista_sortilegios"`
			GradosAdicionalesIdiomas int `json:"grados_adicionales_idiomas"`
			PuntosHistorial          int `json:"puntos_historial"`
		} `json:"medio_troll"`
	} `json:"razas"`
}
