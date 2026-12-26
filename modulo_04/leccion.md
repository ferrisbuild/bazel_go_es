# Módulo 4: Dependencias externas

El proyecto ahora importa un módulo de terceros. Este módulo explica cómo lee Bazel tu `go.mod`, qué puedes importar y qué no, qué versión se compila de verdad y si conviene conservar `go.mod` o borrarlo.

Toda la evidencia se ejecutó el 2026-12-26 con Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 y Go 1.27.3 en macOS 26 arm64, sobre el workspace de `ejercicio/` y con `--disk_cache=`. Las órdenes de `go` se ejecutaron con el SDK de Go que descarga Bazel (`bazel run @rules_go//go -- …`), porque la máquina de medición no tiene Go instalado; aquí se escriben como las teclea quien sí lo tiene. Los tiempos son de esa máquina; lo que importa es la proporción.

## 0. Tus dependencias hoy

```
$ go get rsc.io/quote@v1.5.2
go: added golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
go: added rsc.io/quote v1.5.2
go: added rsc.io/sampler v1.3.0
```

`go.mod` guarda el módulo que pediste y los que llegaron con él, marcados `// indirect`:

```
require (
	golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c // indirect
	rsc.io/quote v1.5.2
	rsc.io/sampler v1.3.0 // indirect
)
```

En `cmd/saludo/main.go` es un import y una llamada:

```go
import "rsc.io/quote"
...
fmt.Println(quote.Go())
```

```
$ go run ./cmd/saludo Gopher
Hola, Gopher.
Don't communicate by sharing memory, share memory by communicating.
```

## 1. Declararlas en Bazel

Gazelle lee el import y escribe una dependencia, pero Bazel no sabe de dónde sale ese módulo:

```
$ bazel run //:gazelle
$ bazel build //...
ERROR: … No repository visible as '@io_rsc_quote' from main repository
```

Se lo dices en `MODULE.bazel`:

```starlark
go_deps = use_extension("@gazelle//:extensions.bzl", "go_deps")
go_deps.from_file(go_mod = "//:go.mod")
use_repo(go_deps, "io_rsc_quote")
```

- `go_deps` es una extensión de Gazelle. `from_file` le pasa tu `go.mod`: de ahí salen los módulos y sus versiones, y de `go.sum` las sumas. En el módulo 2 Bazel todavía no leía `go.mod`; ahora sí.
- `use_repo` hace visible un repositorio para tu código. No la escribes tú:

```
$ bazel mod tidy
INFO: Updated use_repo calls for @gazelle//:extensions.bzl%go_deps
```

El nombre del repositorio es la ruta del módulo al revés y con guiones bajos: `rsc.io/quote` → `io_rsc_quote`; `golang.org/x/text` → `org_golang_x_text`.

Con la extensión declarada, Gazelle escribe la etiqueta correcta:

```starlark
deps = [
    "//saludos",
    "@io_rsc_quote//:quote",
],
```

```
$ bazel run //cmd/saludo -- Gopher
Hola, Gopher.
Don't communicate by sharing memory, share memory by communicating.
```

Detalle medido: si ejecutas Gazelle **antes** de declarar `go_deps`, escribe `@io_rsc_quote//:go_default_library`, el nombre antiguo. Tras declararla y volver a ejecutarlo, lo corrige a `@io_rsc_quote//:quote`.

Si falta `go.sum`, la extensión lo dice y propone la orden:

```
Missing go.sum entry for Go module rsc.io/quote:
    selected by Go: v1.5.2
To correct this:
    Run 'go get rsc.io/quote@v1.5.2' to update go.mod and go.sum.
```

## 2. Lo indirecto no se usa sin declararlo

Importa `rsc.io/sampler`, que no pediste: llegó con `quote`.

```
$ go build ./...
$ echo $?
0
```

Go compila. Bazel no:

```
$ bazel run //:gazelle
$ bazel build //...
ERROR: … No repository visible as '@io_rsc_sampler' from main repository
```

El repositorio existe en el build (lo usa `quote`), pero tu código solo ve los que nombra `use_repo`, y `bazel mod tidy` solo pone ahí las dependencias directas de `go.mod`. Ejecutar `bazel mod tidy` sin más no cambia nada. El arreglo son dos órdenes:

```
$ go mod tidy          # sampler pasa a dependencia directa en go.mod
$ bazel mod tidy       # use_repo(go_deps, "io_rsc_quote", "io_rsc_sampler")
$ bazel run //cmd/saludo -- Gopher
Hola, Gopher.
Don't communicate by sharing memory, share memory by communicating.
Hello, world.
```

Es la misma regla de visibilidad del módulo 2, aplicada a los módulos de terceros: lo que usas, lo declaras.

## 3. Una sola versión para todo el build

```
$ go list -m all
ejemplo.com/curso
golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c
rsc.io/quote v1.5.2
rsc.io/sampler v1.3.0

$ bazel mod show_repo @@gazelle++go_deps+org_golang_x_text
  importpath = "golang.org/x/text",
  version = "v0.44.0",
```

Go compila `x/text` de 2017; Bazel, la v0.44.0. El motivo: `rules_go` 0.66.0 también necesita `golang.org/x/text` (su `go.mod` pide la v0.44.0; el de Gazelle, la v0.22.0), y `go_deps` resuelve una sola versión de cada módulo para todo el build, la más alta. No salió ningún aviso, ni siquiera al volver a evaluar la extensión sin `MODULE.bazel.lock`.

Consecuencia: el mismo programa, compilado con `go build` y con Bazel, puede llevar versiones distintas de un módulo indirecto. Si eso te importa para un módulo concreto, hazlo directo y pide tú la versión.

## 4. ¿Conservar `go.mod` o borrarlo?

Hay equipos que borran `go.mod` y dejan a Bazel como única fuente. Se puede, y así queda:

`go.MODULE.bazel`:

```starlark
go_deps = use_extension("@gazelle//:extensions.bzl", "go_deps")
go_deps.module(
    path = "rsc.io/quote",
    sum = "h1:w5fcysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=",
    version = "v1.5.2",
)
go_deps.module(
    path = "rsc.io/sampler",
    sum = "h1:7uVkIFmeBqHfdjD+gZwtXXI+RODJ2Wc4O7MPEh/QiW4=",
    version = "v1.3.0",
)
go_deps.module(
    path = "golang.org/x/text",
    sum = "h1:qgOY6WgZOaTkIIMiVjBQcw93ERBE4m30iBm00nkL0i8=",
    version = "v0.0.0-20170915032832-14c0d48ead0c",
)
use_repo(go_deps, "io_rsc_quote", "io_rsc_sampler", "org_golang_x_text")
```

`MODULE.bazel`:

```starlark
include("//:go.MODULE.bazel")
```

`BUILD.bazel` de la raíz:

```starlark
# gazelle:prefix ejemplo.com/curso
gazelle(name = "gazelle")
```

Tres cosas medidas:

- **Todos los módulos, también los indirectos.** Con solo `quote` declarado: `No sum for rsc.io/sampler@v1.3.0 found`.
- **`include`.** `MODULE.bazel` puede incluir otros archivos del mismo repositorio. Sirve para que no crezca sin fin: un fragmento por tema (los módulos de Go, las imágenes, las herramientas). `bazel mod tidy` también actualiza el `use_repo` del fragmento (y aquí pone los tres: todo lo declarado con `go_deps.module` cuenta como directo). Vale igual si conservas `go.mod`.
- **Las herramientas de Go se quedan sin módulo.**

```
$ go build ./...
pattern ./...: directory prefix . does not contain main module or its selected dependencies
```

| | Con `go.mod` | Sin `go.mod` |
|---|---|---|
| Versiones | `go get`, `go mod tidy` | a mano: ruta, versión y suma |
| Indirectos | los calcula Go | una entrada por módulo |
| `go build`, `go vet` | funcionan | sin módulo principal |
| Prefijo de Gazelle | lo lee de `go.mod` | `# gazelle:prefix` |
| Qué mantener | `go.mod` y `use_repo` (con `bazel mod tidy`) | solo `go.MODULE.bazel` |
| Formas de compilar | `go` y Bazel | solo Bazel: `go build` da error |

**Cuándo cada una.** Conserva `go.mod` si alguien del equipo usa las herramientas de Go o su editor sobre el repositorio, o si el módulo se publica para que otros lo importen. Bórralo si Bazel es la única forma de compilar y quieres una sola lista: sin `go.mod`, quien intente usar `go` (una persona o un agente de IA que programa en el repositorio) recibe un error, y solo queda Bazel. En este curso, `go.mod` se queda.

No medí el editor en ninguna de las dos variantes.

## 5. Tu flujo diario

**Con `go.mod`**, añadir una dependencia son tres órdenes:

```
$ go get rsc.io/quote@v1.5.2
$ bazel mod tidy
$ bazel run //:gazelle
```

**Sin `go.mod`**, `go get` ya no funciona, y la suma hay que pedirla aparte:

```
$ go get rsc.io/quote@v1.5.2
go: go.mod file not found in current directory or any parent directory.

$ go mod download -json rsc.io/quote@v1.5.2
	"Sum": "h1:w5fcysjrx7yqtD/aO+QwRjYZOKnaM9Uh2b40tElTs3Y=",
```

Con esa suma se escribe la entrada `go_deps.module` en `go.MODULE.bazel`. Declarar solo el módulo que importas no basta:

```
$ bazel build //...
Error in fail: No sum for rsc.io/sampler@v1.3.0 found, update go.sum with:
  bazel run @rules_go//go -- mod tidy
```

El consejo del mensaje no sirve aquí (no hay `go.mod` que ordenar): hay que repetir `go mod download -json` y añadir una entrada por cada indirecto (`rsc.io/sampler`, `golang.org/x/text`). Cuando están todos:

```
$ bazel mod tidy && bazel run //:gazelle
```

```
$ bazel build //...
INFO: Elapsed time: 0.125s, Critical Path: 0.00s

$ bazel clean && bazel build //...
INFO: Elapsed time: 28.759s, Critical Path: 27.08s
INFO: 139 processes: 45 internal, 94 darwin-sandbox.
```

Sin cambios, una décima. En limpio, 29 s y 139 procesos: a la herramienta de `rules_go` y la biblioteca estándar se suman ahora tus dependencias y Gazelle (`//...` incluye `//:gazelle`). Es lo que paga cada máquina limpia de integración continua, en cada ejecución. La solución es el tema del módulo 5.

## 6. Guía rápida de Go a Bazel

| Idea | Con Go | Con Bazel |
|---|---|---|
| Añadir un módulo | `go get` | `go get` + `bazel mod tidy` + `bazel run //:gazelle` |
| Dónde se declaran | `go.mod` | `go_deps.from_file(go_mod = "//:go.mod")` |
| Importar | `import "rsc.io/quote"` | `@io_rsc_quote//:quote` (lo escribe Gazelle) |
| Usar un indirecto | compila | `go mod tidy` + `bazel mod tidy` |
| Versión de un indirecto | la de `go.mod` | la más alta de todo el build |

## 7. Lo que te llevas, y lo que sigue

- Tus dependencias siguen en `go.mod`; Bazel las lee con dos líneas y `bazel mod tidy` mantiene la tercera.
- Solo puedes importar lo que declaraste como directo.
- Hay una sola versión de cada módulo en todo el build, y puede no ser la de tu `go.mod`.
- `include` parte `MODULE.bazel` en fragmentos.

El módulo 5 trae las pruebas y la caché que comparte todo tu equipo.

Cómo una extensión de módulo crea esos repositorios está en la serie "Bazel al descubierto", en el mismo canal.

## 8. Preguntas

1. Tu `go.mod` tiene `github.com/google/uuid`. ¿Qué nombre de repositorio le toca y qué orden lo añade a `use_repo`?
2. Ejecutas Gazelle y `bazel build //...` dice `No repository visible as '@…'`. ¿Qué dos causas distintas viste en este módulo y cómo se arregla cada una?
3. `go build ./...` compila un import de un módulo `// indirect` y Bazel no. ¿Qué regla aplica Bazel y qué gana tu equipo con ella?
4. `go list -m all` y `bazel mod show_repo` dan versiones distintas de `golang.org/x/text`. ¿Por qué, y cuál lleva el binario que construye Bazel?
5. Un compañero propone borrar `go.mod`. Da dos razones a favor y dos en contra, con lo medido.
6. ¿Para qué sirve `include` en `MODULE.bazel`? Propón cómo partirías el de un monorepo con Go, imágenes y herramientas.
7. De los 29 s en limpio, ¿qué parte es tu código? ¿Qué se repite en cada ejecución de integración continua?
