# merp: diseño de la v1

Documento de diseño del motor de juego de rol por REPL (Go). Recoge las decisiones tomadas en la revisión del proyecto. Describe qué se construye y por qué, sin código.

## 1. Alcance de la v1

**Terminado significa:** poder crear un personaje (manual o random), llevarlo a nivel 1 y guardarlo en JSON.

Comandos del REPL en la v1:

- `nuevo`: inicia la creación (incluye la subida a nivel 1).
- `cancelar`: descarta el borrador en curso.
- `ver` y `listar`: consultar personajes y el estado del borrador.

Fuera de la v1: combate, chequeos de habilidad, estado de partida, API, `borrar`, `renombrar`, subida de nivel (2 en adelante) y modo NPC automático.

## 2. Flujo de `nuevo`

Pasos, en orden:

1. **Nombre.** Obligatorio, también en random.
2. **Raza.** El usuario elige un número del menú.
3. **Profesión.** Ídem.
4. **Características.** Se tiran 6 valores. Se puede volver a pedir la tirada sin límite. Luego:
   - Se pregunta si se aplica la regla de profesión, avisando qué va a pasar.
   - Un menú pregunta qué tirada (numeradas) se usa en cada característica; las elegidas se van tachando.
   - Se usan exactamente los valores que salieron, una vez cada uno.
5. **Historial.** Se elige en qué tabla gastar los puntos. Todos los puntos tienen que quedar gastados.
6. **Sortilegios.** Se pide rango y qué listas. Puede no haber listas, pero solo se ofrecen si la profesión tiene acceso a magia.

Los comandos dentro de `nuevo` se pueden reutilizar para cambiar elecciones. Si un cambio anterior deja inválidas elecciones posteriores, el dominio informa cuáles, el REPL las muestra y las descarta con confirmación. Nunca se conserva en silencio una elección que ya no es legal.

No se guarda un personaje sin terminar.

## 3. Principios de diseño

1. **Un solo camino hacia el personaje.** Manual y random producen el mismo pedido en construcción. El `Personaje` solo se construye desde un pedido completo y válido: nunca hay personajes a medias en el dominio ni en disco.
2. **Una responsabilidad por capa.** El REPL parsea formato y rango. El dominio valida todas las reglas de juego. La persistencia solo guarda y lee.
3. **Datos duros separados de datos del usuario.** Las reglas viajan con el programa y son de solo lectura. Los personajes y el contador viven en archivos propios.

## 4. Arquitectura y dependencias

- **Dominio** (reglas y personaje): no importa nada del REPL ni de la persistencia.
- **Persistencia:** importa el dominio. Si el dominio necesita guardar o leer, define una interfaz chica que la persistencia implementa.
- **REPL:** importa dominio y persistencia.
- **`main`:** es el único lugar que los conecta.

## 5. Entrada y claves estables

- El usuario elige por número (menos errores de tipeo). El número existe solo en la capa de entrada.
- Enseguida se traduce a una **clave estable** de la tabla. El JSON guarda siempre la clave, nunca el índice del menú, para que reordenar una tabla no cambie personajes ya guardados.
- En random, la tirada d100 se traduce a clave por rango. En manual, el índice del menú se traduce a clave. Desde ahí el flujo es idéntico.

## 6. Reglas de juego ya definidas

**Características**

- Se usan exactamente los 6 valores tirados, sin repetir ninguno. La tirada original nunca se modifica.
- Regla de profesión (opcional, se pregunta antes de asignar): reemplaza la tirada más baja por 90 y la asigna automáticamente a la característica principal. Todas las profesiones tienen una sola principal. Si se aplica, el menú pasa de 6 a 5 tiradas.
- El bonus de raza se aplica siempre después, sin tocar la tirada original.
- En manual, "conforme" solo confirma el orden de asignación (supuesto, no objetado).

**Historial**

- Los puntos se gastan de a 1 y no pueden quedar puntos sin asignar. Como todas las reglas gastan de a 1 punto, no existe un estado atascado.

**Nombre**

- Se recortan espacios de los extremos, se colapsan los repetidos y se rechaza el vacío.
- Largo máximo definido como constante en las reglas.
- Lista cerrada de caracteres: letras sin acento, dígitos, espacio, guion y apóstrofe. Un carácter inválido da error que indica cuál falló; no se limpia nada por detrás.
- La unicidad se compara en minúsculas. Se chequea al inicio de `nuevo` (aviso temprano) y otra vez al guardar.

## 7. Modo random

- El programa toma las decisiones de azar (raza, profesión, características). El usuario toma las de gasto (historial, sortilegios).
- Por eso el random de la v1 **no produce por sí solo un personaje guardable**. El README debe decirlo así.
- El generador es una capa mínima que solo produce números. La traducción número a clave es una función pura.
- Un modo NPC automático (con una política simple de gasto) queda para un hito posterior; el diseño lo permite porque el pedido completo es el mismo.

## 8. Borrador

- Vive solo en memoria y se pierde al cerrar el REPL; `cancelar` lo descarta.
- Es un tipo distinto del personaje final: un pedido en construcción que puede estar incompleto.

## 9. Identificador y persistencia

- **Id numérico** que aumenta por personaje creado y nunca se reutiliza. Se asigna recién al guardar.
- **Contador** en un archivo de opciones, separado de los personajes.
- **Orden de guardado:** primero se incrementa y guarda el contador, después el personaje. Un hueco de ids es aceptable; un id repetido no.
- **Archivo de personajes:** un JSON con una lista. Se lee completo una vez al arrancar, se mantiene en memoria y se reescribe completo en cada guardado confirmado.
- **Versión de formato** en el archivo desde el primer día.
- **Escritura segura:** cada archivo se escribe a un temporal y se renombra.
- **Respaldo:** 3 copias rotativas del archivo de personajes en cada guardado confirmado. El contador nunca se restaura desde un respaldo.
- **Rutas:** los archivos de personajes y opciones se leen de una ruta configurable. Las tablas de reglas van embebidas en el binario, se cargan una vez al arrancar y son de solo lectura.
- **Renombrar** (futuro) conserva el id.

## 10. Errores

Cuatro categorías que el código puede distinguir: nombre duplicado, elección inexistente, regla de juego violada, estado inválido.

El error de regla violada lleva la elección afectada y la regla que falló. Los tests comparan contra eso, no contra texto. El REPL es el único lugar que convierte errores en frases.

## 11. Estrategia de pruebas

- Traducción tirada a clave, con valores en los bordes de cada rango.
- Regla de profesión y validación de permutación, con entradas escritas a mano.
- Invariantes del random: los campos coinciden con raza y profesión; las características están en el rango d100.
- Test sobre las tablas reales: toda clave referenciada existe y cada tabla de historial permite gastar de a 1 punto (protege el supuesto de la sección 6).
- Persistencia con directorio temporal.

## 12. Plan de construcción

1. **Tablas y claves:** JSON embebidos, carga única, claves estables.
2. **Reglas puras:** tirada a clave, regla de profesión, permutación, bonus de raza.
3. **Dominio:** pedido en construcción, dependencias entre elecciones, errores tipados, construcción del `Personaje`, historial y sortilegios.
4. **Persistencia:** archivo de personajes, contador, orden de guardado, escritura segura, respaldos.
5. **REPL:** parseo, wizard de `nuevo`, `cancelar`, `ver`, `listar`, traducción de errores.
6. **Modo random:** generador de números y capa que alimenta el mismo pedido.
7. **Cierre de la v1:** README ajustado y, después, subida de nivel como una sola operación de nivel N a N+1.

## 13. Riesgos aceptados

- Un cierre accidental durante `nuevo` pierde el borrador. Conviene medir cuánto dura una creación real antes de decidir si duele.
- El random no genera personajes guardables por sí solo en la v1.

## 14. Pendientes

- Decidir si la "ñ" se permite en los nombres.
- `borrar` y `renombrar`: diferidos, a confirmar.
- Reglas finas de historial y sortilegios (costos, topes por tabla, listas por profesión): se revisan al llegar al hito 3, con las tablas reales.