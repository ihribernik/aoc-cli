# TODO

- [] add the inline version for parsing lines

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
