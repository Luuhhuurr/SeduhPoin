@echo off
REM ============================================================
REM  Jalankan SeduhPoin untuk presentasi.
REM  - MySQL XAMPP di 127.0.0.1:3306 (pastikan tidak ada service lain)
REM  - Aplikasi web di http://localhost:8080 (atau :8081 bila 8080 sudah dipakai)
REM ============================================================
cd /d "%~dp0"

REM 1. Nyalakan Apache XAMPP (kalau belum jalan) -> http://localhost/phpmyadmin
if not exist "C:\xampp\apache\logs\httpd.pid" (
    start "" "C:\xampp\apache\bin\httpd.exe"
    timeout /t 3 /nobreak >nul
)

REM 2. Nyalakan MySQL XAMPP (port 3306) bila belum listen
netstat -ano | findstr "127.0.0.1:3306" | findstr "LISTENING" >nul
if errorlevel 1 (
    start "" "C:\xampp\mysql\bin\mysqld.exe" --defaults-file="C:\xampp\mysql\bin\my.ini"
    timeout /t 6 /nobreak >nul
)

REM 3. Pilih port aplikasi: 8080, atau 8081 bila 8080 sudah dipakai (mis. Docker)
set PORT=8080
netstat -ano | findstr "LISTENING" | findstr ":%PORT%" >nul && set PORT=8081
set ADDR=:%PORT%
echo ============================================
echo  SeduhPoin  ->  http://localhost:%PORT%
echo  phpMyAdmin -> http://localhost/phpmyadmin
echo  Login admin: admin@seduhkopi.com / admin123
echo ============================================
go run ./cmd/web
