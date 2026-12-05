@echo off
REM ============================================================
REM  Jalankan SeduhPoin untuk presentasi.
REM  - MySQL XAMPP di 127.0.0.1:3306 (pastikan tidak ada service lain)
REM  - Aplikasi web di http://localhost:8080 (atau 8081/8082 bila 8080-8081 dipakai)
REM ============================================================
cd /d "%~dp0"

REM 0. WSL menyalakan MariaDB + Apache-nya sendiri setelah restart mesin, dan
REM    keduanya merebut port 3306 / 80 -- akibatnya phpMyAdmin 404 dan aplikasi
REM    gagal connect ("Access denied"). Matikan dulu keduanya.
wsl -u root --cd / -e systemctl stop apache2 >nul 2>&1
wsl -u root --cd / -e systemctl stop mysql >nul 2>&1

REM 1. Nyalakan Apache XAMPP (kalau belum jalan) -> http://localhost/phpmyadmin
if not exist "C:\xampp\apache\logs\httpd.pid" (
    start "" "C:\xampp\apache\bin\httpd.exe"
    "%SystemRoot%\System32\timeout.exe" /t 3 /nobreak >nul
)

REM 2. Nyalakan MySQL XAMPP (port 3306) bila belum listen
REM    (mySQL XAMPP listen di 0.0.0.0:3306, jadi jangan dicek lewat 127.0.0.1)
netstat -ano | findstr "LISTENING" | findstr ":3306 " >nul
if errorlevel 1 (
    start "" "C:\xampp\mysql\bin\mysqld.exe" --defaults-file="C:\xampp\mysql\bin\my.ini"
    "%SystemRoot%\System32\timeout.exe" /t 6 /nobreak >nul
)

REM 3. Pilih port aplikasi yang kosong (8080, lalu 8081, 8082, ...)
set PORT=8080
:cari_port
netstat -ano | findstr "LISTENING" | findstr ":%PORT%" >nul
if not errorlevel 1 (
    set /a PORT+=1
    goto cari_port
)
set ADDR=:%PORT%

echo ============================================
echo   SeduhPoin  :  http://localhost:%PORT%
echo   phpMyAdmin :  http://localhost/phpmyadmin
echo   Login admin: admin@seduhkopi.com / admin123
echo ============================================
go run ./cmd/web
