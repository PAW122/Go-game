@echo off
setlocal
pushd "%~dp0.." || exit /b 1
set "CGO_ENABLED=0"
set "musicFlag="
if /I "%~1"=="-no-music" set "musicFlag=-no-music"
if not exist bin mkdir bin
go build -o bin\game.exe .
if errorlevel 1 (
    popd
    exit /b 1
)
go build -o bin\game-server.exe ./cmd/server
if errorlevel 1 (
    popd
    exit /b 1
)
start "Go Game server" bin\game-server.exe
powershell -NoProfile -Command "$until = [DateTime]::UtcNow.AddSeconds(5); do { $client = [Net.Sockets.TcpClient]::new(); try { $client.Connect('127.0.0.1', 3000); exit 0 } catch { Start-Sleep -Milliseconds 150 } finally { $client.Dispose() } } while ([DateTime]::UtcNow -lt $until); exit 1"
if errorlevel 1 (
    echo No server is listening on 127.0.0.1:3000.
    popd
    exit /b 1
)
start "Go Game player 1" bin\game.exe -name Alice %musicFlag%
start "Go Game player 2" bin\game.exe -name Bob %musicFlag%
popd
