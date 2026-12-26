# Ejercicio del módulo 2

El proyecto del módulo 1, ahora con varios paquetes: Bazel 9.3.1, `rules_go` 0.63.0 y Go 1.27.3. No necesitas Go instalado para las órdenes de Bazel. Esta vez hay `go.mod`, como en un repositorio real; Bazel no lo lee.

```
MODULE.bazel                    rules_go y la versión de Go
go.mod                          module ejemplo.com/curso
cmd/saludo/                     go_library + go_binary con embed
cmd/despedida/                  go_binary con srcs
saludos/                        go_library público, dos archivos
saludos/internal/formato/       go_library visible solo desde saludos
```

## Tareas

Antes de cada orden, escribe qué esperas ver. Después ejecútala.

1. **Compila y ejecuta.** `bazel run //cmd/saludo -- TuNombre en` y `bazel run //cmd/despedida -- TuNombre`.
2. **Los paquetes.** `bazel query //...`. Si tienes Go, `go list ./...`. Empareja cada etiqueta con su import path.
3. **De qué depende.** `bazel query "kind(go_library, deps(//cmd/saludo))"`. Repítelo sin `kind(...)`: ¿qué más aparece?
4. **Quién lo usa.** `bazel query "rdeps(//..., //saludos/internal/formato)"` y `bazel query "rdeps(//..., //saludos)"`. ¿Por qué la segunda lista es más corta?
5. **El import prohibido.** En `cmd/despedida/main.go`, importa `ejemplo.com/curso/saludos/internal/formato` y usa `formato.Capitalizar(nombre)`. Agrega `//saludos/internal/formato` a sus `deps` y compila. Lee el error. Si tienes Go, ejecuta también `go build ./...`.
6. **La trampa.** Sin deshacer la tarea 5, cambia la visibilidad de `formato` a `//visibility:public` y compila. ¿Qué pasó con la regla de `internal`? Deshaz las tareas 5 y 6.
7. **Privado por defecto.** Quita `visibility` de `saludos/BUILD.bazel` y compila `//cmd/saludo`. Restaura la línea.
8. **Más estrecho.** Cambia la visibilidad de `formato` a `//saludos:__pkg__` y compila todo. ¿Sigue funcionando? ¿Cuándo dejaría de hacerlo?
9. **Qué se recompila.** Cambia el texto `"."` en `formato.Frase` y ejecuta `bazel build //...`: lee la línea `processes`. Repite cambiando `"Bonjour"` en `saludos/idiomas.go`. Para ver las acciones: `--execution_log_json_file=/tmp/m02.json` y `jq -r '[.mnemonic, .targetLabel] | @tsv' /tmp/m02.json`.
10. **En limpio.** `bazel clean && bazel build //...`. Con el log de ejecución, separa el tiempo de tu código del de la herramienta y la biblioteca estándar. Anota el número: el módulo 5 vuelve sobre él.
11. **Las dos formas.** Convierte `cmd/despedida` a la forma de `cmd/saludo`: un `go_library` privado y un `go_binary` con `embed`.
12. Agrega el paquete `saludos/internal/idiomas`, mueve allí `plantilla` (exportándola) y escribe su `BUILD.bazel` con la visibilidad correcta.
