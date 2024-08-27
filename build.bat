@echo off

echo Compiling for windows/arm64
go build -ldflags "-w" -o bin/remoteDesktop.exe .

rem echo Compiling for linux/arm64
rem set "GOOS=linux" & go build -ldflags "-w" -o bin/remoteDesktop .

echo Stripping username
py stripBinaries.py
