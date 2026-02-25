@echo off
go build -o go.exe cmd/main.go > build.log 2>&1
echo DONE > build_done.txt
