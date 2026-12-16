# Builds lanyard-kv.exe (Windows, no console window) and lanyard-kv (Linux) into this folder.
Push-Location $PSScriptRoot
try
{
    $env:CGO_ENABLED = "0"
    $env:GOOS = "windows"; $env:GOARCH = "amd64"
    go build -trimpath -ldflags "-s -w -H windowsgui" -o lanyard-kv.exe .
    $env:GOOS = "linux"; $env:GOARCH = "amd64"
    go build -trimpath -ldflags "-s -w" -o lanyard-kv .
}
finally
{
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
    Pop-Location
}
