# 使用本机 MSVC 2022 BuildTools 编译 WinInetOfflineFix.asi
$ErrorActionPreference = "Stop"

$msvcVer = "14.44.35207"
$sdkVer  = "10.0.26100.0"
$vsRoot  = "C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\VC\Tools\MSVC\$msvcVer"
$sdkRoot = "C:\Program Files (x86)\Windows Kits\10"

$env:PATH = "$vsRoot\bin\Hostx64\x64;$sdkRoot\bin\$sdkVer\x64;$env:PATH"
$env:INCLUDE = "$vsRoot\include;$sdkRoot\Include\$sdkVer\ucrt;$sdkRoot\Include\$sdkVer\um;$sdkRoot\Include\$sdkVer\shared"
$env:LIB = "$vsRoot\lib\x64;$sdkRoot\Lib\$sdkVer\ucrt\x64;$sdkRoot\Lib\$sdkVer\um\x64"

$srcDir  = Split-Path -Parent $MyInvocation.MyCommand.Path
$gameDir = Split-Path -Parent (Split-Path -Parent $srcDir)
$outAsi  = Join-Path $gameDir "WinInetOfflineFix.asi"
$objFile = Join-Path $srcDir "main.obj"

Push-Location $srcDir
try {
    & cl.exe /nologo /O2 /MT /std:c++20 /EHsc /W4 /utf-8 /LD main.cpp /Fe:"$outAsi" /Fo:"$objFile" /link /NOLOGO /OPT:REF /OPT:ICF kernel32.lib
    Remove-Item -Force -ErrorAction SilentlyContinue $objFile, (Join-Path $gameDir "WinInetOfflineFix.lib"), (Join-Path $gameDir "WinInetOfflineFix.exp")
    Get-Item $outAsi | Select-Object FullName, Length, LastWriteTime | Format-List
} finally {
    Pop-Location
}
