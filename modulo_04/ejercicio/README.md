# Ejercicio del módulo 4

El proyecto del módulo 3, ahora con un módulo de terceros (`rsc.io/quote`): Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 y Go 1.27.3. No necesitas Go instalado: donde dice `go …`, puedes usar `bazel run @rules_go//go -- …`.

```
MODULE.bazel            go_deps.from_file y use_repo
go.mod, go.sum          tus dependencias, como siempre
BUILD.bazel             el target //:gazelle
cmd/saludo/             importa rsc.io/quote
cmd/despedida/          sin dependencias externas
saludos/                los paquetes del módulo 3
```

## Tareas

Antes de cada orden, escribe qué esperas ver. Después ejecútala.

1. **Compila y ejecuta.** `bazel run //cmd/saludo -- "tu nombre"`.
2. **La etiqueta.** Abre `cmd/saludo/BUILD.bazel`. ¿Quién escribió la dependencia externa? Mira qué hay detrás con `bazel query --output=build @io_rsc_quote//:quote`.
3. **Sin `use_repo`.** Borra la línea `use_repo` de `MODULE.bazel` y compila. Lee el error y arréglalo con una orden, sin escribir la línea a mano.
4. **Un indirecto.** Importa `rsc.io/sampler` en `cmd/saludo/main.go` y llama a `sampler.Hello()`. Ejecuta `go build ./...`, después Gazelle y `bazel build //...`. Arréglalo con dos órdenes y mira qué cambió en `go.mod` y en `MODULE.bazel`.
5. **Dos versiones.** Compara `go list -m all` con `bazel mod show_repo @@gazelle++go_deps+org_golang_x_text`. ¿Qué versión de `x/text` usa cada uno y por qué?
6. **Un módulo nuevo.** Añade `github.com/google/uuid` con las tres órdenes del flujo diario y úsalo en `cmd/despedida`.
7. **Sin `go.mod`.** En una copia del ejercicio, borra `go.mod` y `go.sum`. Declara los módulos con `go_deps.module` en un `go.MODULE.bazel` incluido desde `MODULE.bazel`, y añade `# gazelle:prefix` al `BUILD.bazel` de la raíz. Empieza declarando solo `quote` y lee el error. ¿Qué dejó de funcionar al terminar?
8. **En limpio.** `bazel clean && bazel build //...`. Compara procesos y tiempo con el módulo 3.
