# TUnIversalCalc

```
▀▛▘▌ ▌   ▜▘              ▜ ▞▀▖   ▜
 ▌ ▌ ▌▛▀▖▐▌ ▌▞▀▖▙▀▖▞▀▘▝▀▖▐ ▌  ▝▀▖▐ ▞▀▖
 ▌ ▌ ▌▌ ▌▐▐▐ ▛▀ ▌  ▝▀▖▞▀▌▐ ▌ ▖▞▀▌▐ ▌ ▖
 ▘ ▝▀ ▘ ▘▀▘▘ ▝▀▘▘  ▀▀ ▝▀▘ ▘▝▀ ▝▀▘ ▘▝▀
```

Calculadora TUI (interfaz de texto) en **Go** con **Bubble Tea**, construida con arquitectura **Elm** y el ecosistema **Charmbracelet**. Enfocada en **cálculo numérico** (interpolación polinómica) y **álgebra exacta acotada** (factorización, potencias y radicales con fracciones).

## Características

- **Interfaz de paneles divididos** (Grid con Lipgloss):
  - Panel 1 arriba-izquierda: **declaración de objetos** con slash-command (`/puntos (1,2) (3,4)`) que se guardan con **auto-nombre** (`e1`, `i1`, `f1`, `p1`, `t1`...) al pulsar Enter
  - Panel 2 abajo-izquierda: **operación** sobre un objeto por nombre o sobre el último declarado (`/lagrange t1`) — **bloqueado** hasta que haya al menos un objeto
  - Panel 3 derecha: vista de salida con el nombre **TUnIversalCalc en arte ASCII** (smblock, en terminales anchas) o la barra de marca compacta, scroll con barra lateral interactiva y colores por nivel
- **Objetos nombrados**: cada declaración se registra (`e1`, `i1`, `f1`, `t1`, ...) y el comando es *inteligente*: `/lagrange x` usa el último objeto, `/lagrange t1` apunta a uno concreto, y un nombre inexistente da error citando los disponibles
- **LaTeX emulado**: cada declaración/operación muestra la expresión en formato LaTeX (`x^{2} + 3x \cdot 2`) junto a su versión Unicode legible (`2·x² + 3·x·2`)
- **Validación en vivo**: el panel 1 previsualiza el auto-nombre, el LaTeX y la validez mientras escribes; los errores aparecen en la salida
- **Plantillas editables** con campos saltables: paleta de comandos al escribir `/` (lista alfabética con fuzzy match, navegación y Enter para insertar), y `Shift+Tab` recorre los campos (estilo snippets)
- **Renderizado matemático Unicode**: `x^2 → x²`, `sqrt → √`, `pi → π`, `* → ·`, `- → −`, superíndices y subíndices
- Arquitectura Elm real: motor asíncrono vía `tea.Cmd` + `ResultMsg` (la UI no conoce el cálculo)
- Redimensionamiento dinámico (`tea.WindowSizeMsg`), historial de comandos con `↑/↓`, estilos inmutables (sin mutación de globales en `View()`)
- **Interpolación polinómica** (cálculo numérico): declaración de puntos con `/puntos` y dos caminos para el mismo polinomio único — Lagrange y Newton. Newton muestra la tabla completa de diferencias divididas. `symbolic.go` (parser Pratt + derivada/integral/etc. simbólicas) se conserva como base del parser.
- **Factorización de enteros, polinomios y fracciones algebraicas**: al declarar `/expresion 120` o escribir `120` directamente en el panel 1 se detecta el entero y se muestra automáticamente su descomposición en factores primos. `/factorizar` también factoriza polinomios (factor común, diferencia de cuadrados, suma/diferencia de cubos, trinomios, agrupación y raíces racionales) y expresiones racionales: combina numerador y denominador, factoriza ambos y cancela factores comunes. Ejemplos: `4x^2-25 → (2x-5)(2x+5)`, `2x^2+5x-12 → (2x-3)(x+4)`, `(x^2+3x+2)/(x^2-x-2) → (x+2)/(x-2)`, `x^2/(x^2-4)-(x+1)/(x+2) → 1/(x-2)`. Para enteros usa rueda `6k±1`, Miller-Rabin determinista y Pollard Rho.
- **Completar el cuadrado con `/factorizar -cuadrado`**: reescribe una cuadrática `ax^2+bx+c` como `a(x-h)^2+k`, muestra los pasos y el vértice. Ejemplos: `x^2+x+1 → (x + 1/2)^2 + 3/4`, `2x^2-12x+11 → 2*(x - 3)^2 - 7`.
- **Resolución exacta de ecuaciones con `/resolver`**: resuelve lineales, cuadráticas, bicuadradas, racionales, con valor absoluto y radicales con factor común, además de despejes lineales entre variables. Comprueba el dominio y devuelve soluciones reales exactas con radicales simplificados. Ejemplos: `x^4-3x^2+2=0 → x = ±1, ±√2`; `3|x-4|=10 → x = 22/3, 2/3`; `8/h=5/x` para `h → h = 8x/5`.
- **Inecuaciones con `/inecuacion` + `/resolver`**: declara una inecuación y resuélvela con el mismo `/resolver`. Incluye tablas de signos, intervalos abiertos/cerrados, uniones, intersecciones de cadenas y exclusión de denominadores. Ejemplos: `x(x-1)(x+2)>0 → (-2,0) ∪ (1,∞)`; `x^2<2x+8 → (-2,4)`; `(2x-5)/(x+1)<=1 → (-1,6]`.
- **Álgebra exacta acotada**: `/potencia` y `/radical` simplifican productos, cocientes, potencias y raíces con fracciones exactas (`math/big.Rat`), sin pérdida de precisión. Soportan variables de varias letras y raíces n-ésimas con `raiz(n, expr)` o `x^(1/n)`. Ejemplos: `(3a^3b^3)(4ab^2)^2 → 48·a⁵·b⁷`, `sqrt(200)-sqrt(32) → 6·√2`, `raiz(3,16) → 2·∛2`, `((3x^(3/2)y^3)/(x^2y^(-1/2)))^-2 → x/(9y^7)`.
- **Racionalización con `/radicalizar`**: multiplica por el conjugado cuando el numerador o el denominador es un binomio con raíces cuadradas, simplifica el resultado y cancela factores comunes. Ejemplos: `sqrt(10)/(sqrt(5)-2) → 5·√2 + 2·√10`, `(sqrt(4+h)-2)/h → 1/(√(4 + h) + 2)`.
- **Rectas exactas con `/recta`**: declara una recta por dos puntos, por un punto y una pendiente, o por su ecuación general. `/ecuacionrecta` muestra pendiente, ordenada al origen, cortes con los ejes, forma punto-pendiente, pendiente-ordenada y forma general con fracciones exactas. `/paralela`, `/perpendicular`, `/distancia` e `/interseccion` cubren los ejercicios habituales de la ecuación de la recta. `/puntomedio` calcula el punto medio, `/mediatriz` la mediatriz (bisectriz perpendicular) y `/distancia` también admite la distancia entre dos puntos.
- **Circunferencias con `/circunferencia`**: calcula la ecuación exacta a partir del centro y un punto de paso. `/puntos (-1,4) (3,-2)` + `/circunferencia t1` muestra el radio simplificado, la forma estándar y la forma general; también acepta dos objetos con un único punto cada uno (`/circunferencia t1 t2`). Con `-diametro` toma los extremos del diámetro (`/circunferencia -diametro t1`).
- **Conversión exacta de ángulos con `/convertir`**: convierte grados a radianes con `-radianes` y radianes a grados con `-grados`, usando π simbólico y fracciones exactas. Ejemplos: `300° → 5π/3 rad`, `-18° → -π/10 rad`, `5π/6 → 150°`; `2 rad` se muestra como `(360/π)°` con su aproximación decimal.
- **Longitud de arco con `/arco`**: calcula `s = r·θ` con radio exacto (`-radio`) y ángulo en radianes por defecto o grados con `-grados`, usando fracciones y π simbólico. Ejemplos: `/expresion 30` + `/arco -grados -radio 12` → `2π ≈ 6.28319`; `/expresion pi/6` + `/arco -radio 12` → `2π`.
- **Valores exactos trigonométricos con `/trig`**: evalúa `sin`/`sen`, `cos`, `tan`, `sec`, `csc` y `cot` en ángulos especiales múltiplos de 30° o 45°, mostrando cuadrante, ángulo de referencia, signo y resultado exacto con radicales. Ejemplos: `tan(pi/3) → √3`, `sin(7pi/6) → -1/2`, `sec(5pi/3) → 2`. También resuelve identidades de suma, resta y ángulo doble para `sin`/`cos` a partir de datos por variable y su cuadrante: `sin(x+y)` con `-x sin=1/3 -y sec=5/4 -cuadrante I` → `(4 + 6√2)/15`.
- **Comando `/limpiar` y atajo `Ctrl+L`**: borran objetos, historial, salida, inputs y undo/redo de la sesión actual. Funcionan desde cualquier panel y piden confirmación `s/N`; al confirmar, la sesión se guarda vacía y se conserva su nombre.
- **Desarrollo de productos notables**: `/desarrollar` expande productos y potencias enteras de sumas y muestra la fórmula reconocida: cuadrado/cubo de un binomio, suma por diferencia, producto de binomios, cuadrado de un trinomio y binomio de Newton.
- **Sesiones persistentes con autosave**: el trabajo se guarda cada 30 segundos y al salir en `$XDG_DATA_HOME/tuniversalcalc/sessions` (o `~/.local/share/...`). Se puede abrir una sesión concreta por nombre o cambiar entre sesiones con `Ctrl+O`; el selector permite renombrar (`Ctrl+R`), duplicar (`Ctrl+U`) y borrar (`Ctrl+D`).
- **Undo/redo**: `Ctrl+Z` / `Ctrl+Y` con hasta 50 niveles, restaurando declaraciones, historial, foco y salida.
- **Scroll completo en la salida**: barra lateral con pulgar proporcional, clic para saltar, arrastre, rueda, `PgUp`/`PgDn` y `Shift+↑`/`↓`. Si estás leyendo pasos anteriores, la salida nueva no desplaza la vista.
- **Ayuda contextual**: `Ctrl+H` abre una pantalla de ayuda con scroll; `Esc` la cierra.
- **Autocompletado en expresiones**: `Ctrl+Space` sugiere funciones, constantes y objetos declarados; `↑/↓` navega, `Tab`/`Enter` acepta y `Esc` cierra.
- **Evaluación en vivo**: tras una pausa breve, el panel 2 muestra la última línea del resultado de la operación mientras escribes.
- **Tema adaptativo**: los colores se ajustan automáticamente a terminales claras u oscuras.
- **Ratón**: rueda para desplazar la salida, clic/arrastre en la barra lateral y clic para cambiar de panel.
- **Portapapeles**: `F2` copia la salida completa sin códigos ANSI.
- **CLI**: `--session`, `--new`, `--list`, `--no-save`, `--version` y `--help`.

## Requisitos

- Go 1.26 o superior
- [golangci-lint](https://golangci-lint.run/) v2 o superior (solo para `make lint`, `make lint-fix` y `make fmt`)

## Instalación

```bash
git clone https://github.com/b1tcod3/TUnIversalCalc.git
cd TUnIversalCalc
go mod download
```

## Uso

```bash
go run ./cmd/tuniversalcalc
```

### Sesiones y CLI

```bash
go run ./cmd/tuniversalcalc                 # reanuda la última sesión
go run ./cmd/tuniversalcalc --new           # empieza una sesión nueva
go run ./cmd/tuniversalcalc --session "tesis"  # abre o crea "tesis"
go run ./cmd/tuniversalcalc --list         # lista las sesiones guardadas
go run ./cmd/tuniversalcalc --no-save      # modo efímero, sin persistencia
go run ./cmd/tuniversalcalc --version
```

Las sesiones se guardan como JSON en `$XDG_DATA_HOME/tuniversalcalc/sessions/`
(o `~/.local/share/tuniversalcalc/sessions/` si `XDG_DATA_HOME` no está definido).
El guardado es atómico y automático cada 30 segundos; también se guarda al salir.
La barra de estado muestra la sesión activa y un `*` cuando hay cambios sin guardar.

En el selector de sesiones (`Ctrl+O`): `↑/↓` navega, `Enter` abre, `Ctrl+R`
renombra, `Ctrl+U` duplica, `Ctrl+D` borra (confirmación con `y`) y `Esc` cierra.

### Controles

| Tecla            | Acción                                |
| ---------------- | ------------------------------------- |
| `Tab`            | Cambiar entre panel Declaración/Comando (panel 2 solo con objetos declarados). Con la paleta abierta: bajar en la lista |
| `Shift+Tab`      | Saltar al siguiente campo de plantilla. Con la paleta abierta: subir en la lista |
| `↑` / `↓`        | Historial de comandos (panel 2). Con la paleta abierta: mover la selección |
| `Enter`          | Insertar plantilla / declarar o evaluar. Con la paleta abierta: insertar la seleccionada |
| `Ctrl+Z` / `Ctrl+Y` | Deshacer / rehacer |
| `Ctrl+H`         | Abrir/cerrar la ayuda contextual |
| `Ctrl+L`         | Abrir la confirmación de `/limpiar` |
| `Ctrl+O`         | Abrir el selector de sesiones |
| `Ctrl+R` / `Ctrl+U` / `Ctrl+D` | En el selector: renombrar / duplicar / borrar |
| `Ctrl+Space`     | Autocompletar funciones, constantes u objetos |
| `Ctrl+S`         | Guardar la sesión ahora |
| `F2`             | Copiar la salida al portapapeles |
| `Shift+↑` / `Shift+↓` | Scroll línea a línea del panel de salida |
| `PgUp` / `PgDn`  | Scroll de página del panel de salida |
| Rueda del ratón  | Scroll del panel de salida |
| Clic/arrastre en la barra lateral | Saltar o desplazar la salida |
| Clic izquierdo   | Cambiar de panel |
| `Esc`            | Cerrar la paleta/ayuda (si está abierta) o salir |
| `Esc` / `Ctrl+C` | Salir de la aplicación                |

### Uso (flujo)

1. En el panel 1 declara un objeto con slash-command y pulsa **Enter**: `/puntos (1,2) (3,4) (5,6)`, `/funcion 2x+2`, `/ecuacion 2x+2=0`, `/inecuacion x^2<4` o `/expresion x^2+1`. Se registra con auto-nombre (`t1`, `i1`, `f1`, `e1`, `p1`...) y el foco salta al panel 2.
2. En el panel 2 escribe la operación de interpolación, citando el objeto o dejando que use el último: `/lagrange`, `/lagrange t1`, `/newton t1`.
3. La salida paso a paso (con LaTeX emulado, Unicode y errores claros) aparece en el panel derecho. Ejemplo real: `/puntos (1,2) (3,4) (5,6)` → `/lagrange t1` muestra los polinomios base `L0`, `L1`, `L2` y termina con `P(x) = x + 1`; `/newton t1` muestra la tabla completa de diferencias divididas y llega al mismo `P(x) = x + 1` (unicidad).

El panel 2 permanece bloqueado (⛔) mientras no haya al menos un objeto declarado.

### Álgebra exacta

`/potencia` y `/radical` trabajan sobre la expresión completa. Declara primero:

```text
/expresion (3a^3b^3)(4ab^2)^2
/potencia
→ 48*a^5*b^7

/expresion sqrt(200)-sqrt(32)
/radical
→ 6*sqrt(2)

/expresion ((3x^(3/2)y^3)/(x^2y^(-1/2)))^-2
/potencia
→ x/(9*y^7)
```

`/radical` simplifica las raíces que ya contiene la expresión; para extraer una raíz nueva, declárala con `raiz(expr)` o `raiz(n, expr)`. La raíz cuadrada se escribe `raiz(expr)` o `sqrt(expr)`. Las raíces n-ésimas se escriben `raiz(n, expr)` o `x^(1/n)`:

```text
/expresion raiz(3, 16)
/radical
→ 2*raiz(3, 2)   (Unicode: 2·∛2)
```

`/radicalizar` se usa cuando la fracción tiene un binomio con raíces en el
numerador o en el denominador. Multiplica por el conjugado, simplifica y
cancela los factores comunes:

```text
/expresion sqrt(10)/(sqrt(5)-2)
/radicalizar
→ 5*sqrt(2) + 2*sqrt(10)   (Unicode: 5·√2 + 2·√10)

/expresion (sqrt(4+h)-2)/h
/radicalizar
→ 1/(sqrt(4 + h) + 2)   (Unicode: 1/(√(4 + h) + 2))
```

El resultado puede seguir conteniendo raíces; lo importante es que el
binomio original se ha racionalizado y que los factores comunes se han
cancelado.

Para desarrollar productos notables:

```text
/expresion (a+b)^2
/desarrollar
→ a^2 + 2*a*b + b^2   (Unicode: a² + 2·a·b + b²)

/expresion (a+b)(a-b)
/desarrollar
→ a^2 - b^2

/expresion (a+b)^3
/desarrollar
→ a^3 + 3*a^2*b + 3*a*b^2 + b^3
```

La factorización usa `/factorizar` sobre la expresión declarada. Para polinomios:

```text
/expresion 4x^2-25
/factorizar
→ (2*x - 5)*(2*x + 5)

/expresion x^3-3x^2-4x+12
/factorizar
→ (x - 3)*(x - 2)*(x + 2)

/expresion x^3y-4xy
/factorizar
→ x*y*(x - 2)*(x + 2)
```

Para expresiones racionales, `/factorizar` combina las operaciones, factoriza
el numerador y el denominador y cancela los factores comunes:

```text
/expresion (x^2+3x+2)/(x^2-x-2)
/factorizar
→ (x + 2)/(x - 2)

/expresion ((2x^2-x-1)/(x^2-9))*((x+3)/(2x+1))
/factorizar
→ (x - 1)/(x - 3)

/expresion x^2/(x^2-4)-(x+1)/(x+2)
/factorizar
→ 1/(x - 2)

/expresion (y/x-x/y)/(1/y-1/x)
/factorizar
→ -x - y
```

Para completar el cuadrado de una cuadrática, añade la bandera
`-cuadrado`:

```text
/expresion x^2+x+1
/factorizar -cuadrado
→ (x + 1/2)^2 + 3/4

/expresion 2x^2-12x+11
/factorizar -cuadrado
→ 2*(x - 3)^2 - 7
```

La salida muestra los coeficientes, la forma mónica cuando el coeficiente
principal no es 1, el término que se suma y resta, la forma completada y el
vértice. Solo se admiten polinomios de grado 2 en una variable con
coeficientes racionales.

Para resolver ecuaciones, declara primero con `/ecuacion` y usa `/resolver`:

```text
/ecuacion x^2-x-12=0
/resolver
→ x = 4
→ x = -3

/ecuacion x^4-3x^2+2=0
/resolver
→ x = sqrt(2), x = -sqrt(2), x = 1, x = -1
```

`/resolver` infiere la variable si la ecuación tiene una sola. Con varias
variables, indica cuál despejar:

```text
/ecuacion (2x)/(2x+1) = (2x-1)/x
/resolver
→ x = sqrt(2)/2, x = -sqrt(2)/2

/ecuacion 3|x-4| = 10
/resolver
→ x = 22/3, x = 2/3

/ecuacion 2x(4-x)^(-1/2) - 3sqrt(4-x) = 0
/resolver
→ x = 12/5  (dominio x < 4)

/ecuacion 8/h = 5/x
/resolver h
→ h = 8*x/5
```

El solver trabaja con soluciones reales exactas, comprueba denominadores y
dominios de radicales, y descarta soluciones extrañas. No devuelve raíces
complejas; si el discriminante es negativo, indica que no hay soluciones
reales.

Para inecuaciones, declara con `/inecuacion` y usa el mismo `/resolver`:

```text
/inecuacion x(x-1)(x+2)>0
/resolver
→ x ∈ (-2, 0) ∪ (1, ∞)

/inecuacion -4 < 5-3x <= 14
/resolver
→ x ∈ [-3, 3)

/inecuacion x^2 < 2x+8
/resolver
→ x ∈ (-2, 4)

/inecuacion |x-4| < 3
/resolver
→ x ∈ (1, 7)

/inecuacion (2x-5)/(x+1) <= 1
/resolver
→ x ∈ (-1, 6]
```

El resultado muestra los puntos críticos, la tabla de signos y la unión o
intersección de intervalos. En las racionales, los valores que anulan el
denominador nunca se incluyen. Se admiten cadenas con `<`, `<=`, `>` y `>=`.

El orden de los factores puede variar; el producto es equivalente.
La cancelación se apoya en los patrones de factorización soportados; un factor
común que no encaje en ellos puede quedar sin cancelar.

El motor exacto no usa `float64`: los coeficientes y exponentes son fracciones de `math/big.Rat`. No soporta funciones trascendentes (`ln`, `log`, etc.), constantes irracionales (`inf`) ni números complejos; las funciones trigonométricas `sin`/`sen`, `cos`, `tan`, `sec`, `csc` y `cot` se evalúan exactamente solo mediante `/trig` en ángulos múltiplos de 30° o 45° (el resto de comandos exactos no las admite). `/potencia`, `/radical` y `/desarrollar` no admiten división por polinomios que no sean monomios; `/radicalizar` admite fracciones con binomios de raíces cuadradas y `/factorizar` trata expresiones racionales con exponentes enteros. `/factorizar -cuadrado` requiere una cuadrática univariada con coeficientes racionales. `/resolver` cubre lineales, cuadráticas, bicuadradas, racionales, valor absoluto y radicales con factor común; no resuelve ecuaciones radicales arbitrarias ni polinomios de grado superior no factorizables. Las inecuaciones usan extremos racionales exactos; las que producen raíces irracionales no están soportadas todavía. `/circunferencia` parte del centro y un punto de paso o de los extremos del diámetro (`-diametro`); todavía no obtiene centro y radio a partir de una ecuación general. `/convertir` admite números racionales y múltiplos racionales de π; no admite variables, funciones, potencias de π ni expresiones mixtas. `/arco` admite polinomios exactos en π (incluidas potencias como `pi^2`), pero no variables, funciones trigonométricas ni unidades; `-grados` exige un ángulo racional sin π. `/trig` admite una única llamada trigonométrica sin variables, con ángulos múltiplos de 30° o 45° (o racionales en grados con `-grados`); con datos `-x sin=1/3 -y sec=5/4 -cuadrante I` admite identidades `sin`/`cos` de `x+y`, `x-y` y `2x` (el valor conocido debe ser un número o radical simple exacto). No admite expresiones compuestas, ángulos como `pi/12` o `pi/8`, ni identidades simbólicas de `tan`, `sec`, `csc` o `cot`. Para simplificar raíces pares se asume que las variables son positivas (`sqrt(x^2) = x`).

Las variables pueden tener una letra (`x`) o tres o más letras (`alpha`, `beta`, `tasa`). Por compatibilidad con la notación algebraica, dos letras seguidas siguen siendo un producto implícito: `ab = a*b`. Para multiplicar nombres largos usa `*` o un espacio (`alpha*beta`); antes de un paréntesis escribe `alpha*(beta+1)`. `raiz(expr)` es la raíz cuadrada y `raiz(n, expr)` la raíz n-ésima.

### Rectas

Las rectas usan fracciones exactas. Se pueden declarar de tres formas:

```text
/recta (1,2) (3,4)
/recta (1,2) -m -3
/recta 2x+3y-6=0
```

`/ecuacionrecta` muestra todas las formas y características:

```text
/recta (1,2) (3,4)
/ecuacionrecta r1
→ Pendiente: m = 1
→ Ordenada al origen: b = 1
→ Punto-pendiente: y - 2 = 1(x - 1)
→ Pendiente-ordenada: y = x + 1
→ Forma general: x - y + 1 = 0
```

También acepta un objeto `/puntos` con dos o más puntos colineales:

```text
/puntos (1,2) (3,4) (5,6)
/ecuacionrecta t1
```

Para paralelas, perpendiculares y distancias se declara el punto auxiliar con un único punto:

```text
/puntos (5,6)
/paralela r1 t1
/perpendicular r1 t1
/distancia r1 t1
```

`/distancia` también calcula la distancia entre dos puntos, mientras que `/puntomedio` y `/mediatriz` trabajan con dos puntos:

```text
/puntos (-7,4) (5,-12)
/distancia t1
→ Distancia exacta: 20

/puntomedio t1
→ Punto medio: (-1, -4)

/mediatriz t1
→ Pendiente de AB: m = -4/3
→ Pendiente perpendicular: m = 3/4
→ Pendiente-ordenada: y = 3/4*x - 13/4
→ Forma general: 3*x - 4*y - 13 = 0
```

Las tres operaciones aceptan también dos objetos `/puntos` con un único punto cada uno (`/puntomedio t1 t2`, `/mediatriz t1 t2`, `/distancia t1 t2`). Si el objeto de `/distancia t1 t2` ya contiene 2 o más puntos, se conserva la distancia de un punto a la recta definida por ellos.

Y para la intersección se declaran dos rectas:

```text
/recta (1,2) (3,4)
/recta (0,0) -m -1
/interseccion r1 r2
→ Intersección: (-1/2, 1/2)
```

### Circunferencias

`/circunferencia` usa el centro y un punto de paso para calcular el radio y la ecuación. El primer punto de `t1` es el centro:

```text
/puntos (-1,4) (3,-2)
/circunferencia t1
→ Centro: (-1, 4)
→ Punto: (3, -2)
→ Radio: r = sqrt(52) = 2*sqrt(13) ≈ 7.2111
→ Forma estándar: (x + 1)^2 + (y - 4)^2 = 52
→ Forma general: x^2 + y^2 + 2x - 8y - 35 = 0
```

También puede recibir dos objetos con un único punto cada uno. Esta forma evita la restricción de `/puntos` de exigir abscisas distintas, así que sirve para centros y puntos con la misma `x`:

```text
/puntos (0,0)
/puntos (0,5)
/circunferencia t1 t2
→ Centro: (0, 0)
→ Radio: r = 5
→ Forma estándar: x^2 + y^2 = 25
→ Forma general: x^2 + y^2 - 25 = 0
```

Con `-diametro`, los dos puntos son los extremos del diámetro. El centro es su punto medio y el radio es la mitad de la distancia entre ambos; el comportamiento sin la bandera (centro + punto de paso) no cambia:

```text
/puntos (-7,4) (5,-12)
/circunferencia -diametro t1
→ Centro (punto medio): (-1, -4)
→ Diámetro: d = 20
→ Radio: r = 10
→ Forma estándar: (x + 1)^2 + (y + 4)^2 = 100
→ Forma general: x^2 + y^2 + 2x + 8y - 83 = 0
```

La bandera también se acepta al final (`/circunferencia t1 -diametro`) y con dos objetos de un único punto (`/circunferencia -diametro t1 t2`).

El radio se simplifica con radicales exactos y se muestra una aproximación decimal cuando es irracional. La forma general usa coeficientes enteros.

### Ángulos

`/convertir` trabaja sobre una expresión declarada con `/expresion` (o `/funcion`) y recibe una bandera:

```text
/expresion 300
/convertir -radianes
→ Resultado: 300° = 5*pi/3 rad
→ Unicode: 300° = 5·π/3 rad

/expresion -18
/convertir -radianes
→ Resultado: -18° = -pi/10 rad
```

Para el sentido inverso se usa `-grados`. Los múltiplos racionales de π se convierten a grados exactos:

```text
/expresion 5pi/6
/convertir -grados
→ Resultado: 5*pi/6 rad = 150°

/expresion -pi/10
/convertir -grados
→ Resultado: -pi/10 rad = -18°
```

Un número racional sin π se interpreta como radianes y produce un resultado exacto con π en el denominador, además de una aproximación decimal:

```text
/expresion 2
/convertir -grados
→ Resultado exacto: 2 rad = (360/pi)°
→ Aproximación: 114.592°
```

Las banderas también se aceptan como `--radianes` y `--grados`, y el objeto es opcional (se usa el último declarado): `/convertir -radianes`, `/convertir p1 -grados` o `/convertir -grados p1`. Se admite una sola bandera por operación. La conversión usa `math/big.Rat` y π simbólico; solo el valor aproximado se calcula con `float64`.

### Longitud de arco

`/arco` trabaja sobre una expresión angular declarada con `/expresion` (o `/funcion`) y calcula `s = r·θ`. El radio se indica con `-radio` y el ángulo se interpreta en radianes por defecto:

```text
/expresion pi/6
/arco -radio 12
→ Operación: longitud de arco
→ Ángulo: θ = pi/6 rad
→ Radio: r = 12
→ Fórmula: s = r·θ
→ Sustitución: s = 12 · (pi/6)
→ Resultado: s = 2*pi
→ Aproximación: 6.28319
→ Unicode: s = 2·π ≈ 6.28319
```

Con `-grados`, el ángulo se interpreta en grados y se convierte exactamente a radianes antes de multiplicar:

```text
/expresion 30
/arco -grados -radio 12
→ Ángulo: θ = 30° (grados)
→ Conversión: 30° × π/180° = pi/6 rad
→ Resultado: s = 2*pi
→ Unicode: s = 2·π ≈ 6.28319
```

`-radio` es obligatorio y acepta una expresión exacta sin espacios (`12`, `3/2`, `pi/2`, `2+pi/3`). Se aceptan `--radio`, `--grados` y `--radianes`; las banderas pueden ir antes o después del objeto y el objeto es opcional (se usa el último declarado). El radio debe ser positivo y el ángulo no negativo. `-grados` exige un ángulo racional sin π. El resultado no incluye unidades: se expresa en las mismas unidades del radio.

### Trigonometría exacta

`/trig` evalúa una llamada trigonométrica declarada con `/expresion` (o `/funcion`). Por defecto el ángulo se interpreta en radianes y debe ser un múltiplo racional de π:

```text
/expresion tan(pi/3)
/trig
→ Función: tan
→ Ángulo: θ = pi/3 rad = 60°
→ Cuadrante: I (todas las funciones son positivas)
→ Ángulo de referencia: 60° = pi/3 rad
→ Valor de referencia: sin(60°) = sqrt(3)/2, cos(60°) = 1/2
→ Cociente: tan(60°) = sin(60°)/cos(60°) = (sqrt(3)/2)/(1/2) = sqrt(3)
→ Signo en el cuadrante I: positivo
→ Resultado: tan(pi/3) = sqrt(3)
→ Unicode: tan(π/3) = √3

/expresion sin(7pi/6)
/trig
→ Cuadrante: III (tangente y cotangente positivos)
→ Ángulo de referencia: 210° - 180° = 30° = pi/6 rad
→ Valor de referencia: sin(30°) = 1/2
→ Signo en el cuadrante III: negativo
→ Resultado: sin(7*pi/6) = -1/2
→ Unicode: sin(7·π/6) = −1/2

/expresion sec(5pi/3)
/trig
→ Cuadrante: IV (coseno y secante positivos)
→ Ángulo de referencia: 360° - 300° = 60° = pi/3 rad
→ Valor de referencia: cos(60°) = 1/2
→ Recíproco: sec(60°) = 1 / (1/2) = 2
→ Resultado: sec(5*pi/3) = 2
```

Se admiten `sin` (con alias `sen`), `cos`, `tan`, `sec`, `csc` y `cot`. Con `-grados`, el ángulo se escribe en grados como número racional sin π:

```text
/expresion tan(60)
/trig -grados
→ Ángulo: θ = 60° (grados) = pi/3 rad
→ Resultado: tan(60°) = sqrt(3)
```

Los ángulos admitidos son múltiplos exactos de 30° o 45° (`pi/6` o `pi/4`), incluidos `0°`, `90°`, `180°` y `270°`. Los ángulos negativos o mayores que `360°` se reducen módulo `2π` y se muestra su ángulo coterminal. Las funciones no definidas (`tan(pi/2)`, `sec(pi/2)`, `csc(pi)`, `cot(0)`) y los ángulos no soportados (`pi/12`, `pi/8`, `2` rad) dan error. El resultado es exacto con fracciones y radicales, sin decimales.

#### Identidades trigonométricas

Con datos por variable, `/trig` deriva seno y coseno exactos usando la identidad pitagórica y el cuadrante, y aplica las identidades de suma, resta o ángulo doble:

```text
/expresion sin(x+y)
/trig -x sin=1/3 -y sec=5/4 -cuadrante I
→ Dato x: sin(x) = 1/3, cuadrante I
→ Dato y: sec(y) = 5/4, cuadrante I
→ Ángulo x:
   sin(x) = 1/3
   cos^2(x) = 1 - (1/3)^2 = 8/9
   cos(x) = +sqrt(8/9) = 2*sqrt(2)/3
→ Ángulo y:
   sec(y) = 5/4
   cos(y) = 1 / (5/4) = 4/5
   sin^2(y) = 1 - (4/5)^2 = 9/25
   sin(y) = +sqrt(9/25) = 3/5
→ Identidad: sin(x + y) = sin(x)*cos(y) + cos(x)*sin(y)
→ Sustitución: (1/3)*(4/5) + (2*sqrt(2)/3)*(3/5)
→ Productos: 4/15 + 2*sqrt(2)/5
→ Resultado: sin(x + y) = (4 + 6*sqrt(2))/15
→ Aproximación: 0.832352
→ Unicode: sin(x + y) = (4 + 6·√2)/15
```

- Datos por variable: `-x sin=1/3`, `-y sec=5/4`, etc.; se admiten `sin`/`sen`, `cos`, `tan`, `sec`, `csc` y `cot` con valores racionales o radicales simples exactos.
- Cuadrante global con `-cuadrante I` o por variable con `-cuadrante x=II -cuadrante y=III`.
- Expresiones objetivo: `sin(x+y)`, `sin(x-y)`, `cos(x+y)`, `cos(x-y)`, `sin(2x)` y `cos(2x)`.
- El resultado se muestra con denominador común y versión Unicode; si hay radicales se añade una aproximación decimal.
- Los datos deben ser coherentes con el cuadrante; los datos faltantes, variables no usadas, argumentos no lineales (`x*y`, `x^2`, `x/2`) y funciones objetivo distintas de `sin`/`cos` dan error.

### Limpiar el espacio de trabajo

El comando global `/limpiar` borra los objetos, el historial, la salida, los inputs y el undo/redo de la sesión actual. Funciona desde cualquier panel y pide confirmación:

```text
/limpiar
¿Limpiar todo?  s = confirmar · n/Esc = cancelar
```

Al confirmar se conserva el nombre de la sesión y se guarda vacía inmediatamente. Esta acción no se puede deshacer con `Ctrl+Z`; si necesitas conservar el trabajo anterior, cancela y usa `Ctrl+O` para duplicar la sesión antes de limpiar.

### Comandos (con autocompletado por prefijo)

**Paleta de comandos**: escribe `/` y aparece la lista de comandos del panel en **orden alfabético**, filtrada por **fuzzy match** (`/lag` → `lagrange`, `/new` → `newton`). Navega con `↑`/`↓` (o `Shift+Tab`/`Tab`), confirma con `Enter` (inserta la plantilla y coloca el cursor en el primer campo) y cierra con `Esc`. La lista usa scroll si no cabe en el panel. Si escribes el comando completo a mano (o con argumentos), la paleta se cierra sola.

**Panel 1 — declaración** (auto-nombre: `e1`, `i1`, `f1`, `p1`, `t1`, `r1`...):

- `/inecuacion` — `/inecuacion ?` — inecuación con `<`, `<=`, `>` o `>=` (ej. `x^2-2x-8<0` o `-4 < 5-3x <= 14`)
- `/ecuacion` — `/ecuacion ?` — ecuación con un `=` (ej. `2x+2=0`)
- `/expresion` — `/expresion ?` — expresión sin `=`
- `/funcion` — `/funcion ?` — función sin `=`
- `/puntos` — `/puntos ?` — puntos para interpolar, un único punto para operaciones de rectas o dos puntos para circunferencias, distancias, punto medio y mediatriz (ej. `/puntos (1,2) (3,4) (5,6)`, `/puntos (5,6)` o `/puntos (-1,4) (3,-2)`). Acepta fracciones: `(1/2,3/4)`.
- `/recta` — `/recta ?` — recta exacta por dos puntos (`(1,2) (3,4)`), por punto y pendiente (`(1,2) -m -3`) o por ecuación general (`2x+3y-6=0`)

**Panel 2 — operación** (el objeto se puede omitir: se usa el último declarado):

- `/lagrange` — `/lagrange ?` — polinomio interpolador por el método de Lagrange (bases `L_i(x)` + suma ponderada)
- `/newton` — `/newton ?` — polinomio interpolador por diferencias divididas (tabla completa + forma de Newton)
- `/circunferencia` — `/circunferencia ?` — ecuación exacta de una circunferencia desde centro y punto de paso (`/circunferencia t1` o `/circunferencia t1 t2`) o desde los extremos del diámetro (`/circunferencia -diametro t1`)
- `/factorizar` — `/factorizar ?` — factorización de enteros (`/factorizar 120`), polinomios o expresiones racionales (`/factorizar p1`), con factorización del numerador y del denominador y cancelación de factores comunes
- `/factorizar -cuadrado` — completa el cuadrado de una cuadrática univariada y muestra el vértice
- `/resolver` — `/resolver ?` — resolución exacta de ecuaciones e inecuaciones declaradas (ecuaciones lineales/cuadráticas/bicuadradas/racionales/valor absoluto/radicales y despejes lineales; inecuaciones con intervalos y tablas de signos)
- `/desarrollar` — `/desarrollar ?` — desarrollo de productos notables y potencias enteras de sumas
- `/potencia` — `/potencia ?` — simplificación exacta de productos, cocientes y potencias de una expresión o función
- `/radical` — `/radical ?` — simplificación exacta de raíces y exponentes fraccionarios de una expresión o función
- `/radicalizar` — `/radicalizar ?` — racionalización por conjugado de fracciones con binomios de raíces cuadradas
- `/convertir` — `/convertir -radianes ?` — conversión exacta de ángulos: `-radianes` (grados→radianes) o `-grados` (radianes→grados), con banderas `--radianes`/`--grados` y sobre `/expresion` o `/funcion`
- `/arco` — `/arco -radio ?` — longitud de arco exacta `s = r·θ` sobre una `/expresion` o `/funcion` angular, con `-radio r` obligatorio, ángulo en radianes por defecto o `-grados`, y banderas `--radio`/`--grados`/`--radianes`
- `/trig` — `/trig ?` — valor exacto de `sin`/`sen`, `cos`, `tan`, `sec`, `csc` o `cot` en ángulos múltiplos de 30° o 45°, con pasos de cuadrante y ángulo de referencia; con `-x sin=1/3 -y sec=5/4 -cuadrante I` evalúa identidades `sin`/`cos` de sumas, restas y ángulos dobles
- `/ecuacionrecta` — `/ecuacionrecta ?` — pendiente, ordenada al origen, cortes con los ejes y formas de una recta o de puntos colineales
- `/paralela` — `/paralela ? ?` — recta paralela a una recta por un punto
- `/perpendicular` — `/perpendicular ? ?` — recta perpendicular a una recta por un punto
- `/distancia` — `/distancia ? ?` — distancia exacta entre dos puntos (`/distancia t1` o `/distancia t1 t2`) o de un punto a una recta (`/distancia r1 t1`)
- `/puntomedio` — `/puntomedio ?` — punto medio exacto de dos puntos (`/puntomedio t1` o `/puntomedio t1 t2`)
- `/mediatriz` — `/mediatriz ?` — mediatriz (bisectriz perpendicular) de dos puntos (`/mediatriz t1` o `/mediatriz t1 t2`)
- `/interseccion` — `/interseccion ? ?` — intersección de dos rectas, incluidas paralelas y coincidentes
- `/limpiar` — `/limpiar` — comando global: borra objetos, historial, salida, inputs y undo/redo de la sesión actual (confirmación `s/N`)

Ambos métodos de interpolación producen el mismo polinomio único de grado ≤ n para n+1 puntos.

La factorización también se ejecuta sola al declarar una expresión que sea un entero literal:

```text
/expresion 120
120
→ 120 = 2³ · 3 · 5
```

## Calidad

La configuración de `golangci-lint` vive en `.golangci.yml` y cubre corrección,
estilo, complejidad, seguridad y modernización del código. El CI la ejecuta en
cada push y pull request.

```bash
make lint      # analiza todo el proyecto
make lint-fix  # aplica las correcciones automáticas
make fmt       # aplica gofumpt y goimports
```

## Estructura del proyecto

```
.
├── cmd/tuniversalcalc/     # Punto de entrada (flags, sesión y bootstrap de Bubble Tea)
└── internal/
    ├── ui/                 # Interfaz: model, update, view, styles, templates, messages,
    │                       # session, sessionpicker, undo, help, completion, preview,
    │                       # textutil, mouse, clipboard, palette
    ├── engine/             # Declaraciones + interpolación + parser simbólico + motor exacto (exact_*.go)
    └── render/             # Renderizado Unicode y LaTeX emulado (superíndices, raíces, ∫, π, ∞)
```

## Stack tecnológico

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — framework TUI basado en la arquitectura Elm
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — estilos y composición de la interfaz (grid de paneles)
- [Bubbles](https://github.com/charmbracelet/bubbles) — componentes reutilizables (textinput, viewport)
- [x/ansi](https://github.com/charmbracelet/x) — medición y recorte de texto con ANSI y caracteres anchos
- [atotto/clipboard](https://github.com/atotto/clipboard) — copiado al portapapeles

## Créditos

- **Inspiración de UX:** [nascTUI](https://github.com/parnoldx/nascTUI), de [@parnoldx](https://github.com/parnoldx), bajo GPL-2.0. Las ideas de sesiones persistentes, autosave, undo/redo, ayuda contextual, autocompletado, evaluación en vivo y soporte de ratón se reimplementaron para este proyecto; **no se copió código** de nascTUI. El modo hoja multilínea y el backend libqalculate quedan como trabajo futuro.
- **Bubble Tea**, **Lipgloss**, **Bubbles** y **x/ansi** — [Charmbracelet](https://github.com/charmbracelet).
- **fuzzysearch** — [lithammer/fuzzysearch](https://github.com/lithammer/fuzzysearch).
- **Go** — [go.dev](https://go.dev).
- **Banner ASCII** — generado con [`toilet`](https://github.com/cacalabs/toilet) usando la fuente `smblock`.

Ver [CREDITS.md](CREDITS.md) para el detalle de licencias y atribuciones.

## Licencia

Pendiente de decisión. Este repositorio no incorpora código de nascTUI; si en el futuro se copia código GPL-2.0, el proyecto completo deberá distribuirse bajo GPL-2.0.