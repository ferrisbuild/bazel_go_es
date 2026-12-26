# Módulo 3: Gazelle

En el módulo 2 escribiste a mano un `BUILD.bazel` por paquete. Este módulo presenta Gazelle, el programa que los genera y los mantiene a partir de tu código Go.

Toda la evidencia se ejecutó el 2026-12-26 con Bazel 9.3.1, `rules_go` 0.66.0, Gazelle 0.55.0 y Go 1.27.3 en macOS 26 arm64, sin Go instalado en la máquina, sobre el workspace de `ejercicio/` y con `--disk_cache=`. Los tiempos son de esa máquina: fíate de las proporciones. No se midió en Linux ni con ejecución remota.

## 0. Lo que escribiste a mano

El `BUILD.bazel` de `saludos` del módulo 2:

```starlark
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

Los archivos, el import path y las dependencias ya están en tu código Go (`package saludos`, `import "ejemplo.com/curso/saludos/internal/formato"`). Un programa puede leerlos.

## 1. Instalar Gazelle

Dos cambios. En `MODULE.bazel`:

```starlark
bazel_dep(name = "rules_go", version = "0.66.0")
bazel_dep(name = "gazelle", version = "0.55.0")
```

`rules_go` sube de 0.63.0 a 0.66.0: con 0.63.0, Gazelle 0.55.0 no compila con Go 1.27.3 (`export data version 5 is greater than maximum supported version 2`). No probé 0.64 ni 0.65.

Y un target en el `BUILD.bazel` de la raíz:

```starlark
load("@gazelle//:def.bzl", "gazelle")

gazelle(name = "gazelle")
```

Gazelle es un programa escrito en Go. Ese target lo compila con Bazel y lo ejecuta sobre tu repositorio.

**El prefijo sale de `go.mod`.** Para escribir cada `importpath`, Gazelle lee la línea `module ejemplo.com/curso`. Es la primera vez en el curso que Bazel usa `go.mod`. Sin él:

```
$ bazel run //:gazelle
gazelle: …/cmd/despedida: go prefix is not set, so importpath can't be determined for rules. Set a prefix with a '# gazelle:prefix' comment or with -go_prefix on the command line
```

y los `go_library` que escribe salen con `importpath = ""`.

## 2. Generar los BUILD

Borrando los cuatro `BUILD.bazel` del módulo 2:

```
$ bazel run //:gazelle
$ bazel build //...
INFO: Build completed successfully, 21 total actions
$ git status --short
 M cmd/despedida/BUILD.bazel
```

Gazelle no imprime nada: escribe. De los cuatro, tres quedan idénticos byte a byte a los escritos a mano, incluida la visibilidad de `internal`:

```starlark
go_library(
    name = "formato",
    srcs = ["formato.go"],
    importpath = "ejemplo.com/curso/saludos/internal/formato",
    visibility = ["//saludos:__subpackages__"],
)
```

El que cambia es `cmd/despedida`, que en el módulo 2 quedó en la forma corta. Gazelle siempre genera la otra:

```starlark
go_library(
    name = "despedida_lib",
    srcs = ["main.go"],
    importpath = "ejemplo.com/curso/cmd/despedida",
    visibility = ["//visibility:private"],
    deps = ["//saludos"],
)

go_binary(
    name = "despedida",
    embed = [":despedida_lib"],
    visibility = ["//visibility:public"],
)
```

(`git status` muestra además `MODULE.bazel.lock`, que cambia al instalar Gazelle.)

## 3. Tu flujo diario con Gazelle

Agregas un paquete `saludos/horario` y lo importas desde `cmd/despedida/main.go`. Sin ejecutar Gazelle:

```
$ bazel build //...
compilepkg: missing strict dependencies:
	…/cmd/despedida/main.go: import of "ejemplo.com/curso/saludos/horario"
No dependencies were provided.
```

Con Gazelle:

```
$ bazel run //:gazelle
$ bazel run //cmd/despedida -- Gopher
Hasta luego, Gopher.
Buenas noches.
```

Hizo dos cosas: escribió `saludos/horario/BUILD.bazel` y agregó `"//saludos/horario"` a los `deps` de `despedida_lib`.

**El ciclo:** cambias archivos o imports, `bazel run //:gazelle`, compilas.

## 4. Lo que Gazelle respeta

**Tus ediciones se conservan.** Cambiando a mano la visibilidad de `horario` a `["//cmd:__subpackages__"]` y ejecutando Gazelle otra vez, la línea sigue igual.

**Lo que sale de tu código lo corrige.** Agregando a mano `"//saludos/horario"` a los `deps` de `saludos`, que no lo importa:

```
$ bazel run //:gazelle -- -mode=diff
-    deps = [
-        "//saludos/horario",
-        "//saludos/internal/formato",
-    ],
+    deps = ["//saludos/internal/formato"],
```

**`# keep` protege una línea.** Con `"//saludos/horario",  # keep`, el mismo `-mode=diff` no propone nada y termina con 0.

| Quién | Qué mantiene |
|---|---|
| Gazelle | `srcs`, `importpath`, `deps`, `embed` |
| Tú | la `visibility` que cambies, líneas con `# keep` |

También medido: un atributo que Gazelle no conoce (`x_defs`) se conserva, aunque lo cambia de sitio.

## 5. Gazelle en integración continua

Con `-mode=diff`, Gazelle no escribe: muestra lo que cambiaría y, si hay algo, termina con 1.

```
$ bazel run //:gazelle -- -mode=diff
--- cmd/despedida/BUILD.bazel
+++ cmd/despedida/BUILD.bazel
-    deps = ["//saludos"],
+    deps = [
+        "//saludos",
+        "//saludos/horario",
+    ],
$ echo $?
1
```

Esa orden en CI detecta un import nuevo sin su `BUILD` actualizado.

**Gazelle también se compila.**

| Qué | Tiempo |
|---|---|
| `bazel run //:gazelle`, todo compilado | 0.11 s |
| `bazel clean && bazel run //:gazelle` | 28.9 s, 114 procesos |

Ojo: `//...` ahora incluye `//:gazelle`, así que `bazel clean && bazel build //...` también lo compila: 28.4 s y 130 procesos, frente a 0.64 s y 22 procesos con Gazelle ya compilado.

En limpio hay que compilar Gazelle entero, además de la herramienta de `rules_go` y la biblioteca estándar. Es el costo de cada máquina limpia en CI; el módulo 5 vuelve sobre él.

## 6. Guía rápida

| Tarea | Con Gazelle |
|---|---|
| Paquete o import nuevo | `bazel run //:gazelle` |
| Prefijo de los imports | `module …` en `go.mod` |
| Ver qué cambiaría | `bazel run //:gazelle -- -mode=diff` |
| Comprobarlo en CI | `-mode=diff` termina con 1 |
| Proteger una línea tuya | `# keep` |

## 7. Lo que te llevas, y lo que sigue

- Los `BUILD.bazel` de Go los genera Gazelle desde tu código, y salen iguales a los que ya sabes leer.
- Tu ciclo: cambiar código, ejecutar Gazelle, compilar.
- Tus ediciones se conservan, salvo lo que sale del código.
- `-mode=diff` lo vigila en CI.

El módulo 4 trata las dependencias externas: los módulos de terceros.

Qué hay dentro de las reglas que Gazelle escribe está en la serie "Bazel al descubierto", en el mismo canal.

## 8. Preguntas

1. ¿De dónde saca Gazelle el `importpath` de cada `go_library`? ¿Qué pasa si falta `go.mod`?
2. De los cuatro `BUILD.bazel` del módulo 2, ¿cuál cambió al regenerarlos y por qué?
3. Agregas un import y compilas sin ejecutar Gazelle. ¿Qué error ves y qué dos cosas faltan?
4. Cambias a mano una `visibility` y ejecutas Gazelle. ¿Qué pasa? ¿Y si agregas a mano un `deps` que el código no importa?
5. ¿Para qué sirve `# keep`? Da un caso en el que lo necesitarías.
6. ¿Qué hace `-mode=diff` y con qué código termina? ¿Dónde lo pondrías?
7. ¿Por qué la primera ejecución de Gazelle en una máquina limpia tarda mucho más que las siguientes?
