# Ejercicio del Módulo 1

Un proyecto Go corriente con Bazel agregado encima: Bazel 9.3.1, `rules_go` 0.63.0 y Go 1.27.3. No necesitas Go instalado: Bazel lo descarga. No hay `go.mod` por esa única razón; en un repositorio real se queda.

```
MODULE.bazel            rules_go y la versión de Go
cmd/saludo/             un binario de dos archivos, y su variante sin cgo
cmd/formal/             un binario que importa un paquete del repositorio
cmd/donde/              imprime su directorio de trabajo y el del usuario
saludos/                una go_library
```

La primera compilación descarga `rules_go` y el SDK de Go, y compila la biblioteca estándar: cuenta con un minuto.

## Tareas

Antes de cada orden, anota qué esperas ver. Después ejecútala.

1. **Compila y ejecuta.** `bazel run //cmd/saludo -- TuNombre`. Luego `bazel build //cmd/saludo` dos veces seguidas y compara las líneas `Elapsed time` y `processes`.
2. **Los dos guiones.** `bazel run //cmd/saludo --ayuda` y `bazel run //cmd/saludo -- --ayuda`. ¿Quién recibe la opción en cada caso?
3. **Qué se ejecutó.** `bazel clean`, y `bazel build //cmd/saludo --execution_log_json_file=/tmp/m01.json`. Con `jq -r '[.mnemonic, .metrics.totalTime] | @tsv' /tmp/m01.json`, ordena las acciones por tiempo. ¿Cuánto es tu código?
4. **Tu día a día.** Cambia el texto del saludo en `cmd/saludo/saludo.go` y compila. ¿Cuántos procesos, y cuáles? Añade solo un comentario y repite.
5. **Dónde queda.** Ejecuta el binario desde `bazel-bin`. Pregunta la ruta con `bazel cquery //cmd/saludo --output=files`.
6. **`bazel run` y el directorio.** `cd cmd && bazel run //cmd/donde`, y después `../bazel-bin/cmd/donde/donde_/donde`. Compara las dos líneas de cada salida y lee `directorioDelUsuario` en `cmd/donde/main.go`.
7. **Archivo sin declarar.** Quita `"saludo.go"` de `srcs` en `cmd/saludo/BUILD.bazel` y compila `//cmd/saludo`. Lee el error y restaura la línea.
8. **Dependencia sin declarar.** Quita `deps` de `cmd/formal/BUILD.bazel` y compila `//cmd/formal`. Restaura. Después quita `importpath` de `saludos/BUILD.bazel` y repite: ¿qué dice el mensaje y por qué engaña? Restaura, quita `visibility` y repite.
9. **Reproducible.** `shasum -a 256` del binario, `bazel clean`, compila, y otra vez `shasum`.
10. **Trazas y metadatos.** `bazel-bin/cmd/donde/donde_/donde panic` y lee la ruta de la traza. Si tienes Go instalado, copia el ejercicio a otro directorio, añade un `go.mod` con `module ejemplo.com/curso`, compila con `go build -o donde_go ./cmd/donde` y compara la traza y la salida de `go version -m` de los dos binarios.
11. **cgo.** `otool -L bazel-bin/cmd/saludo/saludo_/saludo` (en Linux, `ldd`). Compila `//cmd/saludo:saludo_puro` y repite con su binario. ¿Qué bibliotecas desaparecen?
12. **Otra configuración.** Tras compilar `saludo_puro`, mira `ls bazel-bin/cmd/saludo/` y `readlink bazel-bin`. ¿Dónde está ahora el primer binario? Vuelve a compilar `//cmd/saludo`.
13. Añade un tercer binario `cmd/despedida` que use una función nueva de `//saludos`. Escribe su `BUILD.bazel` a mano.
