# ПЗ №13 — Профилирование pprof

Бекетов Александр Павлович, ЭФМО-01-26. Дата: 23.12.2026.

Сервер /work вычисляет Fib(38), pprof доступен на /debug/pprof/. По умолчанию используется итеративный FibFast; WORK_MODE=slow включает исходную рекурсивную функцию для воспроизводимого сравнения. Требуется Go 1.25+, проверено с Go 1.27.5. Основные каталоги: cmd/api, cmd/load, internal/work, scripts, results.

```powershell
go run ./cmd/api
curl.exe http://localhost:8080/work
# 39088169
```

## Профили и воспроизведение

```powershell
.\scripts\profile.ps1
go tool pprof -top results/cpu-slow.pprof
go tool pprof -list Fib results/cpu-slow.pprof
go tool pprof -http=127.0.0.1:9999 -no_browser results/cpu-slow.pprof
```

В браузере открыть http://127.0.0.1:9999/ui/flamegraph. CPU-профиль снят за 30 секунд под нагрузкой; до и после — 8 клиентов, одинаковая функция Fib(38), 33 секунды нагрузки. Для проверки результата обе версии покрыты TestFib. В results сохранены CPU, heap, goroutine, block и mutex-профили, top/list, граф вызовов SVG и исходный DOT. Для самостоятельного SVG через `go tool pprof -svg` нужен Graphviz; flamegraph работает через pprof -http.

```powershell
go tool pprof -top -inuse_space results/heap-fast.pprof
go tool pprof -top -alloc_space results/heap-fast.pprof
go tool pprof -top results/block.pprof
go tool pprof -top results/mutex.pprof
go test -bench=. -benchmem ./internal/work
```

Для block/mutex использован отдельный режим LOCK_DEMO=1 с краткой задержкой под mutex. Он выключен при основном сравнении. TimeIt пишет время обработчика с вызовом функции; benchmarks измеряют сами функции при n=30. Среднее из трёх прогонов: Fib около 2,51 мс/операцию, FibFast около 4,78 нс/операцию; у обеих 0 B/op и 0 allocs/op. HTTP-нагрузка дала примерно 50 и 88989 запросов/с без ошибок. Эти локальные результаты зависят от клиента, оборудования и стоимости HTTP/логирования.

Heap alloc_space после оптимизации отражает большее число обработанных запросов за то же время; его нельзя сравнивать с inuse_space как одну метрику. Профиль перед оптимизацией показал 99,78% CPU в Fib. Следующие кандидаты для анализа после её ускорения — HTTP и логирование, что видно в профилях.
