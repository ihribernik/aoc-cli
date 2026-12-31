# TODO

- [ ] add the inline version for parsing lines

## Mejoras / refactors

- [ ] Arreglar tests de `internal/inputs`: usar `0o755` y `0o644` en vez de `755`/`644` (permission denied).
- [ ] Arreglar `errors.As` en `internal/run/runner_test.go`: usar `*ConfigurationError`.
- [ ] Centralizar `newInputError` en `internal/puzzle` (`puzzle.NewInputError`) y eliminar los `errors.go` repetidos en `y2015`–`y2025`.
- [ ] Ampliar `internal/solutions/registerAll_test.go` para verificar los 11 años y los 25 días de cada uno (275 solvers).
- [ ] Limpiar helpers de `y2015`:
  - [ ] `day07.go`: corregir `ErrOperantionNotMatch` y revisar/eliminar `New` exportado sin uso.
  - [ ] `day10.go`: corregir `RuntToString` → `runToString` y revisar visibilidad de `Run`/`ParseRun`.
  - [ ] Evaluar extraer `findHashWithPrefix` de `day04.go` a `internal/hashing` si se reutiliza.
  - [ ] Evaluar extraer la lógica de compuertas de `day07.go` a `internal/circuits` si se reutiliza.
- [ ] Agregar tests a `internal/matrix` para `NewBooleanMatrix` y `NewNumericMatrix`.

---

# Code review — `aoc-cli` @ `37420de`

- **Fecha:** 2026-12-30
- **Commit revisado:** `37420de` ("refactor: reuse matrix helpers in day06 and update todo")
- **Ámbito:** auditoría de todo el código: `main.go`, `cmd/`, todos los paquetes de `internal/` y los solvers implementados de `y2015` (días 1–10). Los archivos de 2016–2025 y los días 11–25 de 2015 son scaffolds idénticos de `ErrNotImplemented`; se muestrearon, no se revisaron línea por línea.
- **Nota:** los hallazgos P1-1, P1-2 y parte de P3-1/P3-2 ya estaban listados como tareas en "Mejoras / refactors"; el reporte agrega evidencia, ubicación exacta y el resto de hallazgos.

## Hallazgos

Ordenados de P0 a P3.

### P0 — crítico

No se encontraron problemas críticos (no hay pérdida de datos, superficie de seguridad ni fallo generalizado en el binario de producción).

### P1 — alto

#### P1-1 — El paquete `internal/run` no puede ejecutar sus tests: `errors.As` recibe un valor donde requiere un puntero

- **Ubicación:** `internal/run/runner_test.go:152-153`; el método `Error()` con receptor puntero está en `internal/run/errors.go:17-19`.
- **Categoría:** tests / contrato de errores (vet de Go).
- **Escenario / razonamiento:**

  ```go
  var configurationErr ConfigurationError // tipo valor
  if !errors.As(err, &configurationErr) {
  ```

  `ConfigurationError.Error()` tiene receptor `*ConfigurationError`, por lo que el tipo valor `ConfigurationError` no implementa `error`; solo `*ConfigurationError` sí. `errors.As` exige que el elemento del puntero pasado como destino implemente `error` o sea una interfaz.

  Evidencia reproducida en esta revisión:
  - `go vet ./...` → `internal/run/runner_test.go:153:8: second argument to errors.As must be a non-nil pointer to either a type that implements error, or to any interface type`.
  - `go test ./...` → `FAIL github.com/ihribernik/aoc-cli/internal/run [build failed]` (el vet corre dentro de `go test`).
  - `go test -count=1 -vet=off ./internal/run/` → panic en tiempo de ejecución: `errors: *target must be interface or implement error`.
  - Una prueba standalone confirma que la forma con valor hace panic y que `var ptr *MiError; errors.As(err, &ptr)` funciona. Todos los demás sitios de `errors.As` del repositorio usan la forma correcta de puntero a puntero.
- **Impacto:** los 8 tests del caso de uso central de ejecución nunca se ejecutan; el paso `go test -v ./...` de `.github/workflows/go.yml` falla en cada push/PR y `make test` también falla.
- **Recomendación:** declarar el destino como puntero al tipo de error (igual que en `internal/container/container_test.go:49`):

  ```go
  var configurationErr *ConfigurationError
  if !errors.As(err, &configurationErr) {
  ```

#### P1-2 — Los tests de `internal/inputs` crean archivos con permisos decimales incorrectos y fallan como usuario no root

- **Ubicación:** `internal/inputs/inputs_test.go:124` (`os.MkdirAll(dir, 755)`) y `internal/inputs/inputs_test.go:128` (`os.WriteFile(path, ..., 644)`).
- **Categoría:** tests / permisos de sistema de archivos.
- **Escenario / razonamiento:** `755` y `644` son literales decimales, no octales. `644` decimal es `0o1204`; sus bits de permiso son `0o204`, es decir, el propietario queda con escritura pero **sin lectura**. Como el proceso de test es el propietario del archivo, `os.ReadFile` devuelve `EACCES`.

  Evidencia: `go test ./...` muestra 5 subtests de `TestGetInput` fallando con `open input/2026/day0X.txt: permission denied`, además de errores de limpieza `TempDir RemoveAll cleanup ... permission denied`. El fallo es determinista para un usuario no root (la cuenta local y el runner `ubuntu-latest` de GitHub Actions).
- **Impacto:** el paquete de carga de inputs tiene sus tests en rojo en un checkout limpio; es la segunda causa de que `go test ./...` y la CI fallen.
- **Recomendación:** usar literales octales: `os.MkdirAll(dir, 0o755)` y `os.WriteFile(path, ..., 0o644)`.

### P2 — medio

#### P2-1 — La CLI oculta la causa raíz de los errores de resolución

- **Ubicación:** `cmd/errors.go:17-19` (`cliError.Error()` devuelve solo `message`), `main.go:15` (imprime `err.Error()`), rama de solve en `cmd/errors.go:67-68`; el mensaje exacto está fijado por test en `cmd/errors_test.go:78`.
- **Categoría:** UX / diagnosticabilidad / diseño de errores.
- **Escenario / razonamiento:** `cliError` conserva la causa mediante `Unwrap`, pero su `Error()` la descarta, y `main` imprime únicamente `err.Error()`. El `puzzle.InputError` (año/día/línea/input crudo/motivo), el sentinel `puzzle.ErrNotImplemented` y los detalles del sistema operativo quedan envueltos pero nunca se muestran. Además, `mapRunError` no tiene ramas para `puzzle.InputError` ni para `ErrNotImplemented`.

  Reproducido con un directorio de trabajo temporal (sin tocar el repositorio):
  - Día 11 con un input no vacío (solver stub) → `Error: failed while solving part 1`; el mensaje envuelto `puzzle solution not implemented` no aparece.
  - Día 06 con una línea mal formada → el mismo `failed while solving part 1` genérico, ocultando `invalid input for 2015 day 06 line 1 "turnon ...": invalid instruction`.
- **Impacto:** cualquier fallo durante la resolución es un callejón sin salida desde la terminal; el trabajo de errores con contexto de línea no llega al usuario.
- **Recomendación:** renderizar la cadena de causas (por ejemplo, anexar `e.cause.Error()` en `cliError.Error()` cuando la causa no sea nil, o imprimir los unwraps desde `main`), agregar casos para `puzzle.InputError` y `ErrNotImplemented` en `mapRunError`, y actualizar las aserciones de mensaje exacto de `cmd/errors_test.go`. Si se quiere mantener mensajes cortos por defecto, agregar una bandera `--verbose` que imprima la cadena completa.

#### P2-2 — Day 06: grid en `map[string]...` con claves formateadas; ~250× más lento que un slice plano (medido)

- **Ubicación:** `internal/solutions/y2015/day06.go:61,69-93` (parte 1) y `day06.go:100,108-132` (parte 2); helpers en `internal/matrix/matrix.go:7-27`.
- **Categoría:** performance / diseño de estructuras de datos.
- **Escenario / razonamiento:** la "matriz" es un `map[string]bool`/`map[string]int` cuya clave se construye con `fmt.Sprintf("%d,%d", x, y)`. Los constructores insertan de entrada las 1.000.000 de celdas con `Sprintf`, y el solver vuelve a formatear la misma clave por cada celda visitada.

  Mediciones con el input real (300 instrucciones, 299 líneas):
  - `aoc-cli run -y 2015 -d 6` → **12,3 s**, con respuestas `400410` (parte 1) y `15343601` (parte 2), correctas.
  - Réplica standalone del código actual: bool **5,76 s** y numérico **5,74 s** por separado.
  - Grid plano `[]bool`/`[]int` indexado como `x*1000+y`: **21,5 ms** y **24,0 ms**, con resultados idénticos (~**250×** más rápido).
  - Implementación independiente en Python: mismos resultados en 2,9 s.

  La construcción ansiosa de 1M de entradas también se ejecuta en cada caso unitario de day06 (7 casos), lo que contribuye a los ~6–7 s del paquete `y2015` y a picos grandes de memoria transitoria.
- **Impacto:** el puzzle estrella tarda ~12 s de CPU; los tests son lentos y hay mucha presión de memoria. Las respuestas son correctas: es un problema de performance/diseño, no de exactitud.
- **Recomendación:** usar un slice plano (o `[1000][1000]…`) con índice entero y eliminar la pre-población (los valores cero ya sirven). Como `matrix` solo tiene este consumidor y no tiene tests, lo más simple es inlinear los grids en day06; si el helper se mantiene, devolver grids tipados con `Get`/`Set` y agregar los tests de matrix pendientes.

#### P2-3 — La interfaz exportada `graphs.Graph` filtra el tipo no exportado `edge`

- **Ubicación:** `internal/graphs/contracts.go:3-7` (`GetEdges() map[string][]edge`); tipo `edge` en `internal/graphs/graphs.go:3-6`; implementación y constructor en `graphs.go:12-20`.
- **Categoría:** diseño de API / abstracción innecesaria.
- **Escenario / razonamiento:** un método de una interfaz exportada referencia un tipo no exportado. El código externo puede consumir el mapa devuelto por inferencia, pero **no puede implementar `Graph`** porque no puede nombrar `edge`. La única implementación es `*graph` (no exportada), creada por `New`, y los algoritmos del mismo paquete son los únicos que llaman a `GetEdges`.
- **Impacto:** la interfaz no aporta desacoplamiento y en cambio hace que la superficie pública sea engañosa e imposible de implementar fuera del paquete.
- **Recomendación:** convertir `Graph` en un struct concreto devuelto por `New` (exportar `Edge` solo si el mapa debe seguir siendo público) y hacer que `ShortestHamiltonianPath`/`LongestHamiltonianPath` reciban el tipo concreto. Introducir la interfaz en el consumidor cuando exista una segunda implementación real.

#### P2-4 — Baterías de tests con tablas vacías (cobertura ficticia) y day07 sin ejercitar sus compuertas

- **Ubicación:**
  - `internal/graphs/graphs_test.go`: las 7 funciones tienen slices `tests` vacíos con `// TODO: Add test cases.` (por ejemplo `:12-18`, `:34-40`, `:69-75`); el archivo de 145 líneas no ejecuta ninguna aserción.
  - `internal/directions/directions_test.go`: 5 de 6 funciones tienen tabla vacía (`:37-44`, `:60-65`, `:79-86`, `:101-108`, `:121-125`).
  - `internal/solutions/y2015/day07_test.go:24` y `:59` agregan `"123 -> a"`.
  - `internal/solutions/registerAll_test.go:14-26` solo verifica los días 1 y 10 de 2015.
- **Categoría:** testing / calidad de cobertura.
- **Escenario / razonamiento:** en day07 el wire consultado (`a`) queda asignado directamente a `123`; por tanto `calculateWireValue("a")` nunca evalúa `x,y,d,e,f,g,h,i` y no se ejecuta ninguna rama de AND/OR/LSHIFT/RSHIFT/NOT. La parte 2 usa el mismo input y el mismo resultado esperado, así que el override de `b` y el recálculo tampoco se verifican. Los algoritmos de Hamilton y la matemática de direcciones solo están cubiertos indirectamente por el caso muestra de day09.
- **Impacto:** la suite parece amplia, pero las regresiones en grafos, direcciones o en el solver más complejo (day07, 203 líneas) pasarían desapercibidas.
- **Recomendación:** completar o eliminar el andamiaje de tablas vacías; en day07 quitar la línea fake `123 -> a` y afirmar los valores del ejemplo oficial (`d=72, e=507, f=492, g=114, h=65412, i=65079`), más un caso que verifique el override de la parte 2; ampliar el test de registro a los 11 años × 25 días.

### P3 — bajo

#### P3-1 — `day10`: `ParseRun` es una implementación vacía y los helpers son código muerto

- **Ubicación:** `internal/solutions/y2015/day10.go:19-39` (`lookAndSay`, `RuntToString`, `ParseRun`); los `Solve` devuelven `ErrNotImplemented` en `:46` y `:54`.
- **Categoría:** mantenibilidad / código muerto / trampa de corrección futura.
- **Escenario / razonamiento:** `ParseRun` declara `var runs []Run` y lo devuelve sin ningún bucle, por lo que siempre devuelve nil. `lookAndSay` y `RuntToString` solo se referencian entre sí; nada los llama desde los solvers. `Run`, `ParseRun` y `RuntToString` son exportados.
- **Impacto:** si alguien conecta `lookAndSay` asumiendo que parsea, obtendrá `""` silenciosamente.
- **Recomendación:** implementar el run-length parsing o eliminar los helpers hasta encarar el día; reducir visibilidad (`runToString`, etc.) según el TODO existente.

#### P3-2 — Código muerto, artefacto de cobertura trackeado y archivo sin `gofmt`

- **Ubicación / detalle:**
  - `internal/nodes/nodes.go:1-11`: el paquete completo no tiene referencias en el repositorio.
  - `comparations.HasAny` (`internal/comparations/comparations.go:5-12`) no tiene consumidores de producción, solo su test; además los 5 casos de `comparations_test.go:16-20` se llaman igual, lo que ambigua la identificación de fallos.
  - `internal/solutions/y2015/day07.go:31-37`: el constructor exportado `New` no se usa; `ErrOperantionNotMatch` (`day07.go:10`, con typo) solo se usa internamente en `:72`.
  - `coverage` (raíz): perfil de cobertura obsoleto y trackeado en git que referencia `internal/solutions/registry.go`, archivo ya eliminado; `.gitignore` ignora `*.out` pero no `coverage`.
  - `internal/registry/contracts.go:9-10`: `gofmt -l` marca el archivo (espacio/indentación sobrante en la interfaz `Registry`).
- **Categoría:** mantenibilidad / higiene del repositorio.
- **Recomendación:** eliminar o cablear `nodes` y `comparations`, des-exportar/renombrar lo de day07, ejecutar `git rm --cached coverage` y agregar `coverage` a `.gitignore`, y aplicar `gofmt -w internal/registry/contracts.go`.

#### P3-3 — Inputs vacíos que tapan "no implementado"; error en Part 2 que descarta la Part 1; `--year` sin validar

- **Ubicación:** `internal/run/runner.go:40-53`; validación de flags en `cmd/run.go:21-23`; 265 de 275 archivos de `input/` están en 0 bytes.
- **Categoría:** UX / diseño del flujo de ejecución.
- **Escenario / razonamiento:** todos los días están registrados como stubs y el runner carga el input antes de resolver. Como los inputs de 2016–2025 y los días 11–25 de 2015 son archivos vacíos, `run -y 2015 -d 11` reporta `input file is empty ... download the puzzle input` (verificado) en vez de "solución no implementada". Por otro lado, si la Part 2 falla, el runner devuelve `Result{}` (`runner.go:50-53`) y descarta el valor ya calculado de la Part 1, por lo que la CLI no imprime nada. Finalmente, `parseRunOptions` valida solo `day` (1–25); un año fuera de rango o negativo cae recién en "solver not found".
- **Impacto:** mensajes engañosos para la mayoría de los días andamiados y pérdida de un resultado parcial útil en el flujo por partes de AoC.
- **Recomendación:** no registrar stubs hasta implementarlos, o introducir un marker para que el runner devuelva `ErrNotImplemented` antes de leer el input, o ajustar la redacción; devolver la Part 1 junto al error de la Part 2 e imprimirla; validar también el rango de `--year`.

#### P3-4 — Robustez y diseño menor en `day03`, `directions` y `graphs`

- **Ubicación / detalle:**
  - `internal/solutions/y2015/day03.go:20` y `:43`: `directions.DIRECTIONS[ch]` se indexa sin `comma-ok`; un carácter inesperado devuelve una `Direction` nil y la siguiente llamada a método hace panic. El input real es válido y está normalizado, por lo que el impacto es bajo; días 2/6/7/8/9 ya validan.
  - `internal/directions/directions.go:16-21`: el mapa global `DIRECTIONS` es exportado y mutable (cualquier llamador puede alterar la navegación); `Direction` (`contracts.go:3-11`) es una interfaz para un valor inmutable de dos enteros, cuando un struct concreto sería más simple.
  - `internal/graphs/algorithm.go:11-13` y `:55-57`: se llama a `g.GetEdges()` antes del guard `g == nil`, por lo que un grafo nil (interfaz o `*graph` tipado nil) hace panic antes de llegar a la comprobación. Además, `ShortestHamiltonianPath` devuelve `math.MaxInt` (`algorithm.go:28`) y `LongestHamiltonianPath` devuelve `0` (`algorithm.go:71`) cuando no existe un camino Hamiltoniano completo, valores indistinguibles de una respuesta válida. Hoy es inalcanzable porque el grafo de day09 es completo.
- **Categoría:** robustez / diseño menor.
- **Recomendación:** usar lookup seguro y devolver `InputError` en day03; hacer no exportado/proteger `DIRECTIONS` y considerar un struct concreto; mover el guard nil antes de usar `g`, y devolver `(int, bool)` o error cuando no exista camino.

## Alcance y validación

### Código leído

- `main.go`, `cmd/` completo (`root.go`, `run.go`, `errors.go`, `errors_test.go`).
- Paquetes `internal/`: `run`, `registry`, `inputs`, `matrix`, `graphs`, `container`, `directions`, `comparations`, `nodes`, `puzzle` (contratos, errores, implementaciones y tests existentes).
- Capa de soluciones: `internal/solutions/registerAll.go` y su test; `y2015/register.go`, `contract.go`, `errors.go`, `testhelpers_test.go`; días 1–10 con sus tests; muestra de stubs de `y2015` y otros años.

### Comandos ejecutados y resultados

- `go build ./...` → éxito.
- `go vet ./...` → un diagnóstico: `internal/run/runner_test.go:153` (errors.As).
- `go test -count=1 ./...` → pasan `cmd`, `comparations`, `container`, `directions`, `graphs`, `registry`, `solutions` y `y2015` (~6–7 s); `y2016`–`y2025` sin tests; **fallan** `internal/inputs` (permission denied) e `internal/run` (vet/build failed).
- `go test -count=1 -vet=off ./internal/run/` → panic por el destino incorrecto de `errors.As`.
- `gofmt -l .` → `internal/registry/contracts.go`.
- `golangci-lint`, `staticcheck`, `govulncheck` → no instalados; no se instalaron durante la revisión (la skill lo desaconseja).
- Binario compilado en `/tmp` (sin artefactos en el repositorio) y ejecutado contra los inputs reales de 2015, días 1–9, todos con exit 0:
  - d1 `280/1797`; d2 `1598415/3812909`; d3 `2572/2631`; d4 `254575/1038736`; d5 `255/55`; d6 `400410/15343601`; d7 `46065/14134`; d8 `1371/2117`; d9 `251/898`.
- Benchmark standalone en `/tmp` para day06: implementación actual bool `5,759 s`, numérica `5,738 s`; slice plano `21,5 ms` / `24,0 ms`, mismas respuestas.
- Implementación independiente en Python para day06: `400410` / `15343601` en 2,9 s (cross-check de exactitud).
- Prueba standalone de la regla de `errors.As`: el destino por valor hace panic; el destino `*T` funciona.
- Durante la revisión no se modificó código fuente; `git status` solo mostraba los no trackeados preexistentes `.agents/` y `skills-lock.json`. La única modificación posterior es esta actualización de `TODO.md`, pedida por el usuario.

### Puntos ciegos

- No se verificaron todas las respuestas contra el sitio oficial de AoC (sin cuenta/red): solo day06 se re-implementó de forma independiente; days 1–5/8/9 se validaron con sus tests de muestra y una corrida con input real, y day04 coincide además con su vector de test.
- Los días 11–25 de 2015 y los años 2016–2025 no están implementados.
- No hay concurrencia en el código revisado, por lo que `go test -race` no aportaba señal relevante.
- Los números de performance son de esta máquina y este toolchain; la comparación relativa entre implementaciones sí es directa porque se ejecutó el mismo input en el mismo proceso de benchmark.

## Veredicto

**Request changes.**

El binario de producción compila y los solvers implementados de y2015 parecen correctos (day06 verificado de forma independiente), pero la suite de tests de `main` y la CI están actualmente en rojo por dos defectos pequeños y ya identificados en el TODO (P1-1 y P1-2), y la ruta principal de errores oculta el detalle diagnóstico que el propio código calcula (P2-1). Los fixes de P1 son cambios de una línea; el refactor del grid de day06 es acotado y mostró ~250× de mejora. El resto de P2/P3 puede priorizarse de forma incremental.
