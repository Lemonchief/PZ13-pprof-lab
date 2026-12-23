$ErrorActionPreference='Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
 New-Item -ItemType Directory -Path results -Force | Out-Null
 go build -o bin/app.exe ./cmd/api
 go build -o bin/load.exe ./cmd/load
 foreach ($mode in @('slow','fast')) {
  $env:WORK_MODE=$mode
  $server=Start-Process -FilePath (Join-Path $PWD 'bin/app.exe') -WorkingDirectory $PWD -WindowStyle Hidden -PassThru -RedirectStandardError (Join-Path $PWD "results/$mode-timers.log")
  try {
   Start-Sleep -Seconds 1
   $load=Start-Process -FilePath (Join-Path $PWD 'bin/load.exe') -ArgumentList @('-duration','35s','-c','8') -WindowStyle Hidden -PassThru -RedirectStandardOutput (Join-Path $PWD "results/$mode-load.json")
   Invoke-WebRequest 'http://localhost:8080/debug/pprof/profile?seconds=30' -OutFile "results/cpu-$mode.pprof"
   Wait-Process -Id $load.Id -ErrorAction SilentlyContinue
   Invoke-WebRequest 'http://localhost:8080/debug/pprof/heap?gc=1' -OutFile "results/heap-$mode.pprof"
   go tool pprof -top "results/cpu-$mode.pprof" | Set-Content -Encoding utf8 "results/cpu-$mode-top.txt"
   go tool pprof -top -alloc_space "results/heap-$mode.pprof" | Set-Content -Encoding utf8 "results/heap-$mode-top.txt"
  } finally { Stop-Process -Id $server.Id -ErrorAction SilentlyContinue }
 }
 go test -bench=. -benchmem -count=3 ./internal/work | Set-Content -Encoding utf8 results/benchmarks.txt
 $env:LOCK_DEMO='1';$env:WORK_MODE='fast'
 $server=Start-Process -FilePath (Join-Path $PWD 'bin/app.exe') -WorkingDirectory $PWD -WindowStyle Hidden -PassThru
 try {
  Start-Sleep -Seconds 1
  & ./bin/load.exe -duration 3s -c 8 | Out-Null
  foreach ($kind in @('block','mutex','goroutine')) { Invoke-WebRequest "http://localhost:8080/debug/pprof/$kind" -OutFile "results/$kind.pprof" }
 } finally { Stop-Process -Id $server.Id -ErrorAction SilentlyContinue;Remove-Item Env:LOCK_DEMO -ErrorAction SilentlyContinue }
 if ($LASTEXITCODE -ne 0) { throw 'Profiling failed' }
} finally { Pop-Location }
