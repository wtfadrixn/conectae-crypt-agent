@echo off
setlocal EnableExtensions
chcp 65001 >nul
cd /d "%~dp0"
title Conectae Crypt Agent

rem === Arquivos arrastados para este .bat: processa direto (sem abrir painel) ===
if "%~1"=="" goto :painel
if not exist "%~1" goto :painel
if exist "%~1\" goto :painel
call :achar_exe
if errorlevel 1 goto :sem_exe
set "SENHA="
if /i "%~x1"==".age" goto :rodar
choice /C NS /M "Proteger com senha"
if errorlevel 2 goto :rodar
set "SENHA=--senha"
:rodar
"%EXE%" auto %SENHA% %*
echo.
pause
exit /b 0

:painel
rem Abre no Windows Terminal (melhor suporte a Unicode/cores) quando disponivel.
rem Dentro dele a variavel WT_SESSION existe, entao nao ha reabertura em loop.
if not defined WT_SESSION (
  where wt.exe >nul 2>&1
  if not errorlevel 1 (
    start "" wt.exe -d . cmd /c iniciar.bat %*
    exit /b 0
  )
)
call :achar_exe
if errorlevel 1 goto :sem_exe
"%EXE%" %*
set "RC=%ERRORLEVEL%"
if not "%RC%"=="0" (
  echo.
  echo O agente terminou com codigo %RC%.
  pause
)
exit /b %RC%

:achar_exe
rem Usa o programa ja compilado (nao precisa de Go nem de administrador).
set "EXE=%~dp0bin\crypt-agent.exe"
if exist "%EXE%" exit /b 0
rem Sem o .exe: tenta compilar se o Go ja estiver instalado.
where go >nul 2>&1
if errorlevel 1 exit /b 1
if not exist go.sum go mod tidy
if not exist bin mkdir bin
go build -o bin\crypt-agent.exe .\cmd\crypt-agent
if errorlevel 1 exit /b 1
exit /b 0

:sem_exe
echo.
echo [erro] Nao encontrei bin\crypt-agent.exe e o Go nao esta instalado para compilar.
echo Baixe o projeto completo novamente ou instale o Go: https://go.dev/dl/
pause
exit /b 1
