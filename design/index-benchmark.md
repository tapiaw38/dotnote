# Biblioteca SQLite canónica — resultados de benchmark

- Fecha: 2026-12-22 (perfil temporal, sin tocar `~/.config/Dotnote`)
- CPU: 12th Gen Intel(R) Core(TM) i5-12500H
- Go: 1.27.5 linux/amd64
- Almacén: `<perfil>/library.sqlite` (SQLite canónico con tablas de notas/notebooks/tags/estados/revisiones, FTS5 y conteos derivados)
- Comando: `go test ./internal/adapters/sqliteindex -run '^$' -bench 'Benchmark(IndexSave|Counts50k|Search2Chars50k)' -benchtime=10x -count=1`

| Benchmark | Resultado | Presupuesto |
| --- | ---: | ---: |
| `BenchmarkIndexSave` (50.000 notas, servicio de guardado del editor y lectura de la nota que retorna Wails) | 3.39 ms/op | < 10 ms |
| `BenchmarkCounts50k` (conteos derivados de estados, tags y notebooks) | 0.29 ms/op | < 20 ms |
| `BenchmarkSearch2Chars50k` (búsqueda de 2 caracteres) | 71.96 ms/op | < 100 ms |

Los tres objetivos quedan dentro del presupuesto con margen.
