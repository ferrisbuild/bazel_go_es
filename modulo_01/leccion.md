# Módulo 1: De go build a bazel build

Este módulo es para alguien que ya trabaja con `go mod`, `go build`, `go run`, `go test` y `gopls`, y quiere llevar un proyecto existente a Bazel. No explica cómo funciona Bazel por dentro: explica qué cambia en tu día a día.

Toda la evidencia se ejecutó el 2026-12-25 con Bazel 9.3.1, `rules_go` 0.63.0 y Go 1.27.3 en macOS 26 arm64, sobre el workspace de `ejercicio/`, sin Go instalado en la máquina y con `--disk_cache=` para que ninguna caché en disco tape lo medido. Las órdenes de `go` se ejecutaron con el Go que descargó Bazel, sobre una copia del ejercicio sin los `BUILD.bazel` y con un `go.mod` (`module ejemplo.com/curso`). Los tiempos son de esa máquina: fíate de las proporciones. No se midió en Linux, ni con ejecución remota, ni en una máquina sin Xcode.

## 0. Tu proyecto Go hoy

El ejercicio es un proyecto Go corriente: tres programas en `cmd/` y un paquete, `saludos`, que uno de ellos importa.

```
$ find . -name '*.go' | sort
./cmd/donde/main.go
./cmd/formal/main.go
./cmd/saludo/main.go
./cmd/saludo/saludo.go
./saludos/saludos.go
```

Ese código no se mueve ni se reescribe. Bazel se agrega encima.

Las herramientas de Go hacen cuatro cosas por ti sin que se las pidas:

```
$ go list -f '{{.ImportPath}}: {{.GoFiles}}' ./...          # descubre los archivos de cada directorio
ejemplo.com/curso/cmd/donde: [main.go]
ejemplo.com/curso/cmd/formal: [main.go]
ejemplo.com/curso/cmd/saludo: [main.go saludo.go]
ejemplo.com/curso/saludos: [saludos.go]
$ go list -f '{{.Imports}}' ./cmd/formal                    # lee los import y, con go.mod, arma el grafo
[ejemplo.com/curso/saludos fmt]
$ go env GOVERSION GOCACHE                                  # usa el Go y la caché de la máquina
go1.27.3
/Users/…/Library/Caches/go-build
$ go build ./cmd/saludo && ls                               # deja el binario junto al código
cmd     go.mod  saludo  saludos
```

Bazel hace explícitas esas piezas:

| Lo que Go deducía | Con Bazel |
|---|---|
| Qué archivos forman el paquete | `srcs`, en `BUILD.bazel` |
| De qué paquetes depende | `deps`, en `BUILD.bazel` |
| Con qué versión de Go se compila | `go_sdk`, en `MODULE.bazel` |

En un proyecto real no las escribes tú: las genera y las mantiene Gazelle (módulo 3). El trato es explícito a cambio de tres cosas: el mismo compilador en todo el equipo, compilación incremental en la que puedes confiar y binarios reproducibles.

## 1. Agregar Bazel sin romper tu flujo

```
$ find . -name '*.go' -o -name '*.bazel' | sort
./MODULE.bazel
./cmd/donde/BUILD.bazel
./cmd/donde/main.go
./cmd/formal/BUILD.bazel
./cmd/formal/main.go
./cmd/saludo/BUILD.bazel
./cmd/saludo/main.go
./cmd/saludo/saludo.go
./saludos/BUILD.bazel
./saludos/saludos.go
```

Un `MODULE.bazel` en la raíz y un `BUILD.bazel` en cada directorio con código Go. Los `.go` son los mismos.

`MODULE.bazel`:

```starlark
module(name = "bazel_con_go")

bazel_dep(name = "rules_go", version = "0.63.0")

go_sdk = use_extension("@rules_go//go:extensions.bzl", "go_sdk")
go_sdk.download(version = "1.27.3")
```

- `bazel_dep` trae `rules_go`: las reglas que saben compilar Go.
- `go_sdk.download` fija la versión de Go. Bazel la descarga: es la misma para todo el equipo, tenga cada quien lo que tenga instalado.

`cmd/saludo/BUILD.bazel`:

```starlark
load("@rules_go//go:def.bzl", "go_binary")

go_binary(
    name = "saludo",
    srcs = [
        "main.go",
        "saludo.go",
    ],
)
```

**Dos dudas de cualquier programador de Go.**

- *¿Voy a listar archivos y dependencias a mano?* No. En un proyecto real, Gazelle genera y mantiene los `BUILD.bazel` leyendo tu código Go (módulo 3). Aquí se escriben a mano una vez para entender qué genera.
- *¿Hay que borrar `go.mod`?* No. En un repositorio real se queda: tu editor y `gopls` lo siguen usando. El ejercicio no lo tiene por una sola razón: demostrar que Bazel compila sin Go instalado en la máquina.

La equivalencia es directa:

```
$ go run ./cmd/saludo Gopher
Hola, Gopher.
$ bazel run //cmd/saludo -- Gopher
INFO: Running command line: bazel-bin/cmd/saludo/saludo_/saludo <args omitted>
Hola, Gopher.
```

`//cmd/saludo` es una etiqueta: el paquete `cmd/saludo` (el directorio que tiene un `BUILD.bazel`) y, dentro, el target `saludo`. Escrito entero es `//cmd/saludo:saludo`; cuando el target se llama como el directorio, se puede omitir.

Lo que va antes de `--` es para Bazel; lo que va después, para tu programa:

```
$ bazel run //cmd/saludo --ayuda
ERROR: --ayuda :: Unrecognized option: --ayuda
$ bazel run //cmd/saludo -- --ayuda
Hola, --ayuda.
```

Un argumento que no empieza por guion (`bazel run //cmd/saludo Gopher`) llega al programa también sin `--`; ponerlos siempre evita la sorpresa.

Y en la máquina donde se midió no hay Go instalado:

```
$ go version
zsh: command not found: go
$ bazel build //cmd/saludo
INFO: Build completed successfully, 1 total action
```

## 2. Tu flujo diario

La primera compilación, con todo ya descargado:

```
$ bazel build //cmd/saludo
INFO: Elapsed time: 27.087s, Critical Path: 25.34s
INFO: 14 processes: 10 internal, 4 darwin-sandbox.
```

De los 14 procesos, 10 son trabajo interno de Bazel que no lanza ningún programa. Los otros cuatro, según el log de ejecución:

| Acción | Qué hace | Tiempo |
|---|---|---|
| `GoToolchainBinaryBuild` | compila la herramienta con la que `rules_go` construye | 14,1 s |
| `GoStdlib` | compila la biblioteca estándar de Go | 9,8 s |
| `GoCompilePkg` | compila tu paquete | 0,04 s |
| `GoLink` | enlaza el binario | 0,35 s |

Casi nada de ese tiempo es tu código, y se paga una sola vez. Tu día a día es esto:

```
$ bazel build //cmd/saludo            # sin cambios
INFO: Elapsed time: 0.100s, Critical Path: 0.00s
INFO: 1 process: 1 internal.
$ bazel build //cmd/saludo            # tras editar cmd/saludo/saludo.go
INFO: Elapsed time: 0.488s, Critical Path: 0.40s
INFO: 4 processes: 2 internal, 2 darwin-sandbox.
```

Editar un archivo ejecuta dos acciones: `GoCompilePkg` de ese paquete y `GoLink`. Añadir solo un comentario también ejecuta las dos.

La primera vez de todas, con las descargas de `rules_go` y del SDK incluidas, fueron 47 s en esta máquina; ese número depende de la red.

## 3. ¿Dónde queda el binario?

Con `go build` quedaba junto al código. Con Bazel:

```
$ bazel build //cmd/saludo
Target //cmd/saludo:saludo up-to-date:
  bazel-bin/cmd/saludo/saludo_/saludo
$ bazel-bin/cmd/saludo/saludo_/saludo Gopher
Hola, Gopher.
```

Queda en `bazel-bin/`, dentro de un directorio con el nombre del target y un guion bajo. `bazel-bin` es un enlace simbólico a la salida de Bazel.

**La trampa de `bazel run`.** Construye y ejecuta, pero no en tu directorio. `cmd/donde/main.go` imprime dónde está:

```
$ cd cmd && bazel run //cmd/donde
os.Getwd(): <output_base>/execroot/_main/bazel-out/darwin_arm64-fastbuild/bin/cmd/donde/donde_/donde.runfiles/_main
directorioDelUsuario(): …/ejercicio/cmd
```

El directorio de trabajo es un árbol dentro de la salida de Bazel. Un programa que abre `config.yaml` con una ruta relativa no lo va a encontrar ahí.

**Patrón correcto.** `bazel run` deja el directorio desde el que lanzaste la orden en `BUILD_WORKING_DIRECTORY` (y la raíz del workspace en `BUILD_WORKSPACE_DIRECTORY`). Las rutas relativas del usuario se resuelven contra esa variable cuando existe, y contra `os.Getwd()` cuando no:

```go
func directorioDelUsuario() string {
	if dir := os.Getenv("BUILD_WORKING_DIRECTORY"); dir != "" {
		return dir
	}
	dir, _ := os.Getwd()
	return dir
}
```

```
$ cd cmd && ../bazel-bin/cmd/donde/donde_/donde      # lanzado directamente
os.Getwd(): …/ejercicio/cmd
directorioDelUsuario(): …/ejercicio/cmd
```

## 4. Archivos y paquetes internos

**Los archivos.** `go build` descubría los del directorio. Bazel compila los que están en `srcs`. Si quitas `"saludo.go"` de la lista:

```
$ bazel build //cmd/saludo
ERROR: cmd/saludo/BUILD.bazel:3:10: GoCompilePkg cmd/saludo/saludo.a failed: (Exit 1): builder failed: …
cmd/saludo/main.go:13:14: undefined: saludo
```

El archivo sigue en el disco, pero el compilador no lo recibe. Te va a pasar al crear un archivo nuevo: hay que agregarlo, o dejar que Gazelle lo haga.

**Los paquetes.** `cmd/formal/main.go` importa un paquete del mismo repositorio:

```go
import (
	"fmt"

	"ejemplo.com/curso/saludos"
)
```

Del lado de Bazel, ese import se conecta en tres lugares que tienen que coincidir:

| Archivo | Lo que dice |
|---|---|
| `cmd/formal/main.go` | `import "ejemplo.com/curso/saludos"` |
| `saludos/BUILD.bazel` | `importpath = "ejemplo.com/curso/saludos"` |
| `cmd/formal/BUILD.bazel` | `deps = ["//saludos"]` |

```starlark
go_library(
    name = "saludos",
    srcs = ["saludos.go"],
    importpath = "ejemplo.com/curso/saludos",
    visibility = ["//visibility:public"],
)
```

```starlark
go_binary(
    name = "formal",
    srcs = ["main.go"],
    deps = ["//saludos"],
)
```

- `importpath` lleva exactamente el texto del `import`.
- `visibility` dice qué otros paquetes de Bazel pueden depender de la librería. Por defecto, ninguno fuera del suyo.
- `deps` lleva la etiqueta de la librería.

Si quitas `deps`:

```
$ bazel build //cmd/formal
compilepkg: missing strict dependencies:
	…/cmd/formal/main.go: import of "ejemplo.com/curso/saludos"
No dependencies were provided.
Check that imports in Go sources match importpath attributes in deps.
```

"Estrictas" quiere decir que cada target declara lo que su código importa directamente; no vale que el paquete llegue a través de otra dependencia.

Dos variantes del fallo, medidas al preparar el ejercicio:

| Qué falta | Qué dice Bazel |
|---|---|
| `importpath` en la librería, con `deps` bien puesto | el mismo `missing strict dependencies … No dependencies were provided`: el mensaje engaña, la dependencia sí está |
| `visibility` en la librería | `Visibility error: target '//saludos:saludos' is not visible from target '//cmd/formal:formal'`, antes de compilar nada |

En un proyecto real, estas líneas las escribe Gazelle a partir de tus imports.

## 5. Qué cambia en el binario

El binario de Bazel no es idéntico al de `go build`. Tres diferencias.

**Es reproducible.**

```
$ shasum -a 256 bazel-bin/cmd/saludo/saludo_/saludo
2d5f50f3982e9498f9898fe09155c0d1ed65d8e961e2a95ce2a040b7b5f0dabb
$ bazel clean && bazel build //cmd/saludo
$ shasum -a 256 bazel-bin/cmd/saludo/saludo_/saludo
2d5f50f3982e9498f9898fe09155c0d1ed65d8e961e2a95ce2a040b7b5f0dabb
```

Medido en la misma máquina y el mismo directorio. Entre máquinas no lo medí.

**Las trazas no llevan rutas de tu disco.**

```
$ go build -o donde_go ./cmd/donde && ./donde_go panic
main.main()
	/Users/…/copia_go/cmd/donde/main.go:21 +0x120
$ bazel-bin/cmd/donde/donde_/donde panic
main.main()
	cmd/donde/main.go:21 +0x120
```

**Lleva menos metadatos.**

```
$ go version -m donde_go
donde_go: go1.27.3
	path	ejemplo.com/curso/cmd/donde
	mod	ejemplo.com/curso	(devel)
	build	-buildmode=exe
	build	-compiler=gc
	build	CGO_ENABLED=1
	…
$ go version -m bazel-bin/cmd/donde/donde_/donde
bazel-bin/cmd/donde/donde_/donde: go1.27.3
	path	cmd/donde
```

Si tu programa usa `runtime/debug.ReadBuildInfo` para mostrar su versión, en el binario de Bazel no va a encontrar el módulo ni las opciones. La alternativa se llama stamping y tiene su sitio en un módulo posterior.

Tamaños, por si alguien pregunta: 1,56 MB el de Bazel y 2,45 MB el de `go build` para `saludo`. No investigué de dónde sale la diferencia.

## 6. cgo y binarios puros

Igual que `go build` (fíjate en `CGO_ENABLED=1` en la salida de `go version -m`), `rules_go` deja cgo activado por defecto. El binario se enlaza con el compilador de C de la máquina, contra bibliotecas del sistema:

```
$ otool -L bazel-bin/cmd/saludo/saludo_/saludo
	/usr/lib/libresolv.9.dylib
	/usr/lib/libSystem.B.dylib
	/System/Library/Frameworks/Foundation.framework/Versions/C/Foundation
	/usr/lib/libobjc.A.dylib
```

Con las herramientas de Go apagarías cgo con `CGO_ENABLED=0`. En Bazel, el equivalente es `pure = "on"` en el `go_binary`:

```
$ bazel build //cmd/saludo:saludo_puro
INFO: Elapsed time: 8.991s, Critical Path: 8.74s
INFO: 13 processes: 10 internal, 3 darwin-sandbox.
$ otool -L bazel-bin/cmd/saludo/saludo_puro_/saludo_puro
	/usr/lib/libSystem.B.dylib
	/usr/lib/libresolv.9.dylib
```

El costo: la biblioteca estándar se compila otra vez, en su versión pura (`GoStdlib`, 8,2 s de esos 9). Una sola vez.

Para quien quiera ver de dónde sale: `bazel aquery 'mnemonic("GoLink", //cmd/saludo)'` muestra la acción de enlazado con `CGO_ENABLED=1`, `-extld …/cc_wrapper.sh` y un `PATH` con `/usr/bin:/bin`; en `saludo_puro`, `CGO_ENABLED=0` y sin compilador de C.

Un efecto lateral: `saludo_puro` se construye en otra configuración, y tras construirlo el enlace `bazel-bin` apunta a otro directorio (`bazel-out/darwin_arm64-fastbuild-ST-2c5af747e1f8/bin`). `bazel-bin/cmd/saludo/saludo_/saludo` deja de existir en esa ruta hasta que vuelves a construir `//cmd/saludo`. La ruta estable la da `bazel cquery //cmd/saludo --output=files`.

**Cuál usar.** Si tu código o tus dependencias llaman a C, necesitas cgo. Si es Go puro, `pure = "on"`: el binario deja de depender del compilador de C de la máquina, y es la base de la compilación cruzada (módulo 9).

## 7. Guía rápida de Go a Bazel

| Tarea | Con Go | Con Bazel |
|---|---|---|
| Compilar todo | `go build ./...` | `bazel build //...` |
| Correr con argumentos | `go run ./cmd/saludo Gopher` | `bazel run //cmd/saludo -- Gopher` |
| Listar paquetes o targets | `go list ./...` | `bazel query //...` |
| Ubicar el binario | `go build -o saludo` | `bazel cquery --output=files //cmd/saludo` |
| Desactivar cgo | `CGO_ENABLED=0` | `pure = "on"` |

Dos más, para medir: la línea `INFO: N processes` del build dice qué se ejecutó de verdad, y `--execution_log_json_file=f.json` con `jq -r '[.mnemonic, .metrics.totalTime] | @tsv' f.json` dice cuánto tardó cada acción.

## 8. Lo que te llevas, y lo que sigue

- Tu código Go no cambió: Bazel se agregó encima.
- Lo que Go resolvía en silencio ahora está escrito, y en un proyecto real lo mantiene Gazelle.
- La primera compilación paga la herramienta y la biblioteca estándar una vez; después, medio segundo.
- El binario es reproducible.

El módulo 2 parte un proyecto en paquetes: `go_library`, `importpath` y visibilidad.

Este curso enseña a usar `rules_go`. Cómo funciona Bazel por dentro (qué es una acción, por qué una configuración distinta duplica el trabajo, qué es el árbol de runfiles) está en la serie «Bazel al descubierto», en el mismo canal.

## 9. Preguntas

1. Añades `cmd/saludo/despedida.go` con una función nueva y la llamas desde `main.go`. `go build` funciona y `bazel build //cmd/saludo` falla. ¿Qué mensaje esperas, de qué acción, y qué línea de qué archivo cambias?
2. La primera compilación tardó 27 s y la segunda una décima. Un compañero concluye que "Bazel compila Go muy lento". Con la tabla de la sección 2, ¿qué le respondes, y qué medirías para saber cuánto tarda de verdad su paquete?
3. Un programa lee `config.yaml` del directorio actual. Funciona lanzado desde `bazel-bin` y falla con `bazel run`. Explica por qué con la sección 3 y da dos arreglos distintos.
4. `main.go` importa `ejemplo.com/curso/saludos`, `deps` tiene `//saludos`, y Bazel dice `missing strict dependencies … No dependencies were provided`. ¿Qué miras primero?
5. Tu pipeline firma el binario y compara la huella entre dos ejecuciones de CI. Con `go build` nunca coincidía. ¿Qué dos propiedades de la sección 5 lo explican, y qué pierdes a cambio?
6. Quieres una imagen de contenedor mínima, sin bibliotecas de C. ¿Qué atributo cambias, qué acción se vuelve a ejecutar y por qué `bazel-bin` deja de mostrar el otro binario?
7. Tu equipo usa `gopls`. Al agregar Bazel, ¿qué haces con `go.mod`, y quién mantiene los `BUILD.bazel` cuando alguien añade un import?
