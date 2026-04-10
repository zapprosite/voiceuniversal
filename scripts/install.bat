@echo off
echo VoiceUniversal Setup
echo ====================

rem Detect GPU
nvidia-smi >nul 2>&1
if %errorlevel%==0 (
    set "GPU=nvidia"
) else (
    set "GPU=cpu"
)

rem Download
echo Downloading VoiceUniversal...
powershell -Command "Invoke-WebRequest -Uri 'https://github.com/voiceuniversal/releases/latest/voiceuniversal-0.1.0-windows-amd64.zip' -OutFile 'voiceuniversal.zip'"
powershell -Command "Expand-Archive -Force voiceuniversal.zip"

rem Setup
mkdir %USERPROFILE%\.voiceuniversal 2>nul
copy config.yaml %USERPROFILE%\.voiceuniversal\

echo.
echo VoiceUniversal installed!
echo.
echo Next steps:
echo   1. Install Ollama: winget install ollama
echo   2. Run: voiceuniversal init
