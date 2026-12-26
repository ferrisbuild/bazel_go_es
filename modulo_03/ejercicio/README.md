# Ejercicio del módulo 3

El proyecto del módulo 2 con Gazelle instalado: Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 y Go 1.27.3. No necesitas Go instalado. Todos los `BUILD.bazel` de `cmd/` y `saludos/` los escribió Gazelle.

```
MODULE.bazel                  rules_go y gazelle
BUILD.bazel                   el target //:gazelle
go.mod                        de aquí sale el prefijo de los imports
cmd/saludo, cmd/despedida     los dos programas
saludos/                      el paquete público
saludos/internal/formato/     el paquete interno
saludos/horario/              el paquete nuevo de este módulo
```

## Tareas

Antes de cada orden, escribe qué esperas ver. Después ejecútala.

1. **Compila y ejecuta.** `bazel run //cmd/despedida -- TuNombre`.
2. **Desde cero.** Borra los `BUILD.bazel` de `cmd/` y `saludos/` (no el de la raíz) y ejecuta `bazel run //:gazelle`. Mira `git status` y `git diff`: ¿qué cambió respecto a lo que había?
3. **Sin prefijo.** Renombra `go.mod`, repite la tarea 2 y lee el mensaje. Mira el `importpath` que escribió. Restaura `go.mod` y vuelve a ejecutar Gazelle.
4. **Un paquete nuevo.** Crea `saludos/emoji/emoji.go` con una función y úsala desde `cmd/saludo/main.go`. Compila sin ejecutar Gazelle y lee el error. Ejecuta `bazel run //:gazelle -- -mode=diff`, después sin `-mode=diff`, y compila.
5. **Tu edición.** `saludos/horario/BUILD.bazel` tiene la visibilidad cambiada a mano. Ejecuta Gazelle: ¿sigue ahí? Cámbiala a `["//visibility:private"]` y compila: ¿quién deja de compilar?
6. **Lo que no es tuyo.** Agrega a mano `"//saludos/horario"` a los `deps` de `saludos/BUILD.bazel` y ejecuta `-mode=diff`. Después márcalo con `# keep` y repite.
7. **En CI.** Quita un import de un `main.go` sin ejecutar Gazelle. ¿Con qué código termina `bazel run //:gazelle -- -mode=diff`? Escribe la línea que pondrías en tu integración continua.
8. **El costo.** `bazel clean && bazel run //:gazelle` y otra vez `bazel run //:gazelle`. Compara los tiempos.
