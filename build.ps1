# Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$dist = 'dist'
if (Test-Path $dist) { Remove-Item $dist -Recurse -Force }
New-Item -ItemType Directory -Force $dist | Out-Null

$env:CGO_ENABLED = '1'

# Stamp the build with the git tag, so the update check compares against a real
# version. A working tree with no tag keeps the constant in internal/version.
$tag = git describe --tags --abbrev=0 2>$null
if ($LASTEXITCODE -eq 0 -and $tag) {
    $ver = $tag -replace '^v', ''
    $verFlag = "-X dxclash/internal/version.Current=$ver"
    Write-Host "Version: $ver (from git tag $tag)"
} else {
    $verFlag = ''
    Write-Warning "No git tag found: the build keeps its built-in version"
}

go build -trimpath -ldflags "-s -w -H windowsgui $verFlag" -o (Join-Path $dist 'DXClash.exe') .
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

$adbSrc = if ($env:ADB_SRC) { $env:ADB_SRC } else { 'third_party\adb' }
foreach ($f in 'adb.exe', 'AdbWinApi.dll', 'AdbWinUsbApi.dll') {
    $p = Join-Path $adbSrc $f
    if (Test-Path $p) { Copy-Item $p $dist -Force } else { Write-Warning "$f not found in $adbSrc" }
}

function Walk-Imports {
    param([string]$Root, [string]$Entry, [string]$Objdump)

    $seen = @{}
    $pending = [System.Collections.Queue]::new()
    $pending.Enqueue($Entry)
    while ($pending.Count) {
        $name = $pending.Dequeue()
        if ($seen.ContainsKey($name)) { continue }
        $seen[$name] = $true
        $path = Join-Path $Root $name
        if (-not (Test-Path $path)) { continue }
        & $Objdump -p $path 2>$null |
            Select-String 'DLL Name:' |
            ForEach-Object { ($_ -split 'DLL Name:')[1].Trim() } |
            Where-Object { Test-Path (Join-Path $Root $_) } |
            ForEach-Object { $pending.Enqueue($_) }
    }
    $seen.Keys | Where-Object { Test-Path (Join-Path $Root $_) }
}

$tessSrc = 'third_party\tesseract'
if (-not (Test-Path (Join-Path $tessSrc 'tesseract.exe'))) {
    $tessSrc = if ($env:TESSERACT_SRC) { $env:TESSERACT_SRC } else { Join-Path $env:ProgramFiles 'Tesseract-OCR' }
}
if (-not (Test-Path (Join-Path $tessSrc 'tesseract.exe'))) {
    Write-Warning "Tesseract-OCR not installed: dist\tesseract was not created"
    Write-Host "Built $dist\DXClash.exe"
    exit 0
}

$tessOut = Join-Path $dist 'tesseract'
New-Item -ItemType Directory -Force (Join-Path $tessOut 'tessdata') | Out-Null
Copy-Item (Join-Path $tessSrc 'tessdata\eng.traineddata') (Join-Path $tessOut 'tessdata') -Force

Copy-Item (Join-Path $tessSrc 'tessdata\configs') (Join-Path $tessOut 'tessdata') -Recurse -Force

$objdump = (Get-Command objdump -ErrorAction SilentlyContinue).Source
if ($objdump) {
    $files = Walk-Imports -Root $tessSrc -Entry 'tesseract.exe' -Objdump $objdump
    Write-Host "Tesseract: shipping $($files.Count) of $((Get-ChildItem $tessSrc -File).Count) files"
} else {
    Write-Warning "objdump not found (MinGW): shipping the whole Tesseract folder"
    $files = Get-ChildItem $tessSrc -File | Select-Object -ExpandProperty Name
}
foreach ($f in $files) { Copy-Item (Join-Path $tessSrc $f) $tessOut -Force }

$strip = (Get-Command strip -ErrorAction SilentlyContinue).Source
if ($strip) {
    Get-ChildItem $tessOut -File | ForEach-Object { & $strip --strip-all $_.FullName 2>$null }
} else {
    Write-Warning "strip not found (MinGW): Tesseract keeps its debug symbols (~200 MB)"
}

$tessExe = Join-Path $tessOut 'tesseract.exe'
$langs = & $tessExe --list-langs 2>&1
if ($LASTEXITCODE -ne 0 -or $langs -notcontains 'eng') {
    throw "packaged Tesseract cannot run or has no English data: $langs"
}
$probe = 'assets\storage_digits\0.png'
$tsv = & $tessExe $probe stdout --psm 11 tsv 2>&1
if ($LASTEXITCODE -ne 0 -or ($tsv | Select-Object -First 1) -notmatch '^level\s') {
    throw "packaged Tesseract has no tsv output mode (tessdata\configs missing): internal/wall needs it"
}

$size = [math]::Round((Get-ChildItem $dist -Recurse -File | Measure-Object Length -Sum).Sum / 1MB, 1)
Write-Host "Built $dist\DXClash.exe ($size MB total)"