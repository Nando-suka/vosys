# Run voting-system locally with common env defaults.
$env:PORT = "8080"
$env:GIN_MODE = "debug"

if (-not $env:DB_DSN) {
    $env:DB_DSN = "root:@tcp(127.0.0.1:3306)/dbvoting?charset=utf8mb4&parseTime=True&loc=Local"
}

if (-not $env:AUTH_ENABLED) {
    $env:AUTH_ENABLED = "true"
}
if (-not $env:ADMIN_EMAIL) {
    $env:ADMIN_EMAIL = "admin@voting.local"
}
if (-not $env:ADMIN_PASSWORD) {
    $env:ADMIN_PASSWORD = "admin123"
}
if (-not $env:JWT_SECRET) {
    $env:JWT_SECRET = "dev-secret-change-in-production"
}

Write-Host "Starting voting-system on http://localhost:$($env:PORT)"
Write-Host "AUTH_ENABLED=$($env:AUTH_ENABLED)"
go run .
