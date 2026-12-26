# Módulo 2: Paquetes, importpath y visibilidad

El proyecto del módulo 1 creció: ahora son varios paquetes Go, uno de ellos interno. Este módulo explica cómo se escribe eso en Bazel y qué cambia en tu día a día.

Toda la evidencia se ejecutó el 2026-12-26 con Bazel 9.3.1, `rules_go` 0.63.0 y Go 1.27.3 en macOS 26 arm64, sobre el workspace de `ejercicio/`, sin Go instalado en la máquina y con `--disk_cache=`. Las órdenes de `go` se ejecutaron con el Go que descargó Bazel, sobre una copia del ejercicio sin los `BUILD.bazel`. Los tiempos son de esa máquina: fíate de las proporciones. No se midió en Linux ni con ejecución remota.

## 0. Tu proyecto crece

```
ejercicio/
├── cmd/
│   ├── despedida/main.go
│   └── saludo/main.go
├── go.mod
└── saludos/
    ├── idiomas.go
    ├── internal/formato/formato.go
    └── saludos.go
```

Dos programas, un paquete `saludos` con dos archivos y, dentro, un paquete interno `formato`. Esta vez hay `go.mod`, como en cualquier repositorio real.

```
$ go list ./...
ejemplo.com/curso/cmd/despedida
ejemplo.com/curso/cmd/saludo
ejemplo.com/curso/saludos
ejemplo.com/curso/saludos/internal/formato
```

Cuatro paquetes: uno por directorio. Su nombre completo es la línea `module` de `go.mod` más la ruta del directorio.

## 1. Un directorio, un paquete, un go_library

Cada directorio que es un paquete Go lleva su `BUILD.bazel`. `saludos/BUILD.bazel`:

```starlark
load("@rules_go//go:def.bzl", "go_library")

go_library(
    name = "saludos",
    srcs = [
        "idiomas.go",
        "saludos.go",
    ],
    importpath = "ejemplo.com/curso/saludos",
    visibility = ["//visibility:public"],
    deps = ["//saludos/internal/formato"],
)
```

- `srcs`: los archivos del paquete.
- `importpath`: el nombre con el que otros lo importan. Es la misma cuenta que hace Go: `module ejemplo.com/curso` de `go.mod`, más `saludos`. Bazel no lee `go.mod` para esto: lo escribes tú y tiene que coincidir con el `import` (módulo 1, sección 4).
- `deps`: los paquetes que su código importa.

Dos recordatorios. En un proyecto real estos archivos los genera y los mantiene Gazelle (módulo 3). Y `go.mod`, en este curso, se queda: tu editor y `gopls` lo siguen usando.

## 2. El grafo de paquetes

`cmd/despedida/BUILD.bazel` declara una sola dependencia:

```starlark
go_binary(
    name = "despedida",
    srcs = ["main.go"],
    deps = ["//saludos"],
)
```

`formato` termina dentro del binario, pero `despedida` no lo importa, así que no lo declara. En `deps` va lo que tu código importa directamente.

De qué depende un programa:

```
$ go list -deps ./cmd/saludo | grep ejemplo
ejemplo.com/curso/saludos/internal/formato
ejemplo.com/curso/saludos
ejemplo.com/curso/cmd/saludo
$ bazel query "kind(go_library, deps(//cmd/saludo))"
//cmd/saludo:saludo_lib
//saludos:saludos
//saludos/internal/formato:formato
```

`deps(X)` es todo lo que X necesita; `kind(go_library, …)` deja solo los `go_library`. Sin el filtro salen también los archivos y las piezas de `rules_go`.

Quién usa un paquete, la pregunta que haces antes de cambiar una firma:

```
$ bazel query "rdeps(//..., //saludos/internal/formato)"
//cmd/despedida:despedida
//cmd/saludo:saludo
//cmd/saludo:saludo_lib
//saludos:saludos
//saludos/internal/formato:formato
```

`rdeps(universo, X)` es todo lo que, dentro del universo, depende de X directa o indirectamente (X incluido).

## 3. internal y visibilidad

En Go, un paquete bajo un directorio `internal/` solo se puede importar desde el árbol que contiene a ese directorio. Si `cmd/despedida`, que está fuera de `saludos/`, importa `formato`:

```
$ go build ./...
package ejemplo.com/curso/cmd/despedida
	cmd/despedida/main.go:8:2: use of internal package ejemplo.com/curso/saludos/internal/formato not allowed
```

En Bazel esa protección se escribe en `visibility`:

```starlark
go_library(
    name = "formato",
    srcs = ["formato.go"],
    importpath = "ejemplo.com/curso/saludos/internal/formato",
    visibility = ["//saludos:__subpackages__"],
)
```

Con ese valor, el mismo import prohibido (y `//saludos/internal/formato` en `deps` de `despedida`) falla antes de compilar nada:

```
$ bazel build //cmd/despedida
ERROR: …/cmd/despedida/BUILD.bazel:3:10: in go_binary rule //cmd/despedida:despedida: Visibility error:
target '//saludos/internal/formato:formato' is not visible from
target '//cmd/despedida:despedida'
```

**La trampa.** Bazel no conoce la regla de `internal` de Go: solo obedece a `visibility`. Con `visibility = ["//visibility:public"]` en `formato`, ese mismo estado compila:

```
$ bazel build //cmd/despedida
Target //cmd/despedida:despedida up-to-date:
  bazel-bin/cmd/despedida/despedida_/despedida
```

El nombre del directorio ya no protege nada. Protege lo que escribes. Y como `go build` sí lo rechaza, un repositorio donde conviven los dos puede compilar con Bazel y fallar con Go.

**Patrón correcto.** Para un paquete `x/internal/y`, `visibility = ["//x:__subpackages__"]`: el paquete `x` y todo lo que cuelga de él, que es lo que permite Go.

Los valores de `visibility`:

| Quién puede depender | Valor |
|---|---|
| Solo su propio `BUILD.bazel` (lo que pasa si no pones nada) | — |
| Un paquete concreto | `//saludos:__pkg__` |
| Un paquete y lo que cuelga de él | `//saludos:__subpackages__` |
| Cualquiera | `//visibility:public` |

Medido: sin `visibility` en `//saludos`, `bazel build //cmd/saludo` da `Visibility error: target '//saludos:saludos' is not visible from target '//cmd/saludo:saludo_lib'`. Y con `//saludos:__pkg__` en `formato`, el ejercicio compila, porque solo `saludos` lo importa.

## 4. El binario también es un paquete

`cmd/despedida` usa la forma del módulo 1: los archivos en el `go_binary`. `cmd/saludo` usa la otra:

```starlark
go_library(
    name = "saludo_lib",
    srcs = ["main.go"],
    importpath = "ejemplo.com/curso/cmd/saludo",
    visibility = ["//visibility:private"],
    deps = ["//saludos"],
)

go_binary(
    name = "saludo",
    embed = [":saludo_lib"],
    visibility = ["//visibility:public"],
)
```

El código del paquete `main` va en un `go_library` privado, y el `go_binary` no tiene archivos: con `embed`, incrusta ese paquete y lo enlaza.

```
$ bazel run //cmd/saludo -- gopher en
Hello, Gopher.
$ bazel run //cmd/despedida -- gopher
Hasta luego, Gopher.
```

Para quien lo usa no cambia nada. Es la forma que documenta Gazelle para sus `BUILD` generados; no pude comprobarlo aquí, porque Gazelle 0.55.0 y 2.0.0-beta.3 no compilaron con Go 1.27.3. Queda para el módulo 3.

Un detalle medido: con `embed`, tocar `main.go` ejecuta dos `GoCompilePkg` (`saludo_lib` y `saludo`), 0.04 s cada uno.

## 5. ¿Qué se recompila?

Qué acciones ejecuta `bazel build //...` según lo que cambies (del log de ejecución):

| Cambio | Acciones | Tiempo |
|---|---|---|
| Nada | — | 0.09 s |
| El cuerpo de `Frase`, en `formato` | `GoCompilePkg` de `formato`; `GoLink` de los dos binarios | 0.55 s |
| Un texto en `saludos/idiomas.go` | `GoCompilePkg` de `saludos`, `despedida`, `saludo_lib` y `saludo`; `GoLink` de los dos binarios | 0.61 s |
| Un espacio en `cmd/saludo/main.go` | `GoCompilePkg` de `saludo_lib` y `saludo` | 0.15 s |

En el segundo caso, `saludos` no se recompila aunque importa `formato`: lo que `formato` exporta no cambió. En el tercero sí se recompilan los que importan `saludos`. No investigué por qué ese cambio altera lo exportado y el otro no.

Con las herramientas de Go, `go build -v ./...` (que no enlaza cuando hay varios `main`) lista los paquetes que compila: tras el cambio en `formato`, `formato` y `saludos`; tras el cambio en `idiomas.go`, `saludos` y los dos programas.

**En limpio.**

```
$ bazel clean && bazel build //...
INFO: Elapsed time: 28.205s, Critical Path: 26.37s
INFO: 23 processes: 14 internal, 9 darwin-sandbox.
```

De esos 28 s, 14.0 s son la herramienta de `rules_go` y 10.7 s la biblioteca estándar: los mismos del módulo 1. Tus cinco compilaciones suman 0.2 s. En tu máquina eso se paga una vez. En integración continua, cada máquina limpia lo paga de nuevo en cada ejecución. El módulo 5 vuelve sobre este número.

## 6. Guía rápida de Go a Bazel

| Idea | Con Go | Con Bazel |
|---|---|---|
| Un paquete | un directorio | `go_library` |
| Su nombre | módulo de `go.mod` + ruta | `importpath` |
| Sus dependencias | `go list -deps ./cmd/saludo` | `bazel query "deps(//cmd/saludo)"` |
| Quién lo usa | — | `bazel query "rdeps(//..., //saludos)"` |
| Protegerlo | directorio `internal/` | `visibility` |

## 7. Lo que te llevas, y lo que sigue

- Cada paquete Go es un `go_library`, con el import path que ya tenía.
- En `deps` va solo lo que tu código importa.
- `internal` se escribe como `visibility`, y Bazel obedece a lo escrito, no al nombre del directorio.
- Cambiar un paquete recompila lo justo; compilar en limpio vuelve a pagar la herramienta y la biblioteca estándar.

El módulo 3 presenta Gazelle, que escribe todos estos `BUILD.bazel` a partir de tu código.

Cómo consigue `rules_go` que Bazel compile un lenguaje que no conoce, y cómo funciona Bazel por dentro (qué es una acción, por qué un resultado idéntico corta la recompilación, cómo se evalúa la visibilidad) está en la serie "Bazel al descubierto", en el mismo canal.

## 8. Preguntas

1. Agregas el paquete `saludos/internal/idiomas`. ¿Cuántos `BUILD.bazel` nuevos necesitas, qué `importpath` lleva y de dónde sale cada parte?
2. `cmd/despedida` no declara `//saludos/internal/formato` en `deps`, y el binario lo contiene. ¿Por qué no hace falta? ¿Cuándo sí haría falta?
3. Vas a cambiar la firma de `formato.Frase`. ¿Qué orden te dice qué targets revisar, y qué significa cada argumento?
4. Un compañero pone `//visibility:public` en un paquete `internal` «para que compile». ¿Qué protección se pierde, quién lo detectaría y qué valor debió usar?
5. Quitas `visibility` de `//saludos`. ¿Qué mensaje esperas, y en qué momento de la compilación aparece?
6. Cambias un texto dentro de `formato.Frase` y ejecutas `bazel build //...`. Con la tabla de la sección 5, ¿qué acciones corren y cuál no? ¿Qué muestra `go build -v ./...` para el mismo cambio?
7. Tu pipeline arranca en un contenedor limpio. De los 28 s de la sección 5, ¿cuántos son tu código? ¿Qué se repite en cada ejecución?
