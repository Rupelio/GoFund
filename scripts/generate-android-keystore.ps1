# Generates a permanent Android release keystore for br.com.gofund.app OUTSIDE the git repository.
# Run once in PowerShell: .\scripts\generate-android-keystore.ps1

$ErrorActionPreference = 'Stop'
$outDir = Join-Path $env:USERPROFILE 'gofund-keys'
New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$ksPath = Join-Path $outDir 'gofund-release.keystore'
$alias = 'gofund-release'

if (Test-Path $ksPath) {
  Write-Host "Keystore ja existe em: $ksPath" -ForegroundColor Yellow
} else {
  $pw = Read-Host 'Digite uma senha forte para a Keystore (guarde em um gerenciador de senhas!)'
  if ($pw.Length -lt 8) {
    throw 'A senha precisa ter pelo menos 8 caracteres.'
  }
  keytool -genkey -v `
    -keystore $ksPath `
    -alias $alias `
    -keyalg RSA `
    -keysize 2048 `
    -validity 10000 `
    -storepass $pw `
    -keypass $pw `
    -dname "CN=GoFund, OU=Mobile, O=GoFund, L=Curitiba, S=PR, C=BR"

  Write-Host "`nKeystore criada com sucesso em: $ksPath" -ForegroundColor Green
  Write-Host "NUNCA commite esse arquivo no Git! Faca backup seguro (Google Drive/cofre de senhas)." -ForegroundColor Yellow
}

$b64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes($ksPath))
$b64File = Join-Path $outDir 'ANDROID_KEYSTORE_BASE64.txt'
Set-Content -Path $b64File -Value $b64 -NoNewline

Write-Host "`n=== PROXIMO PASSO NO GITHUB ===" -ForegroundColor Cyan
Write-Host "GitHub -> Repositorio GoFund -> Settings -> Secrets and variables -> Actions -> New repository secret:"
Write-Host "  1. ANDROID_KEYSTORE_BASE64   -> copie o conteudo de: $b64File"
Write-Host "  2. ANDROID_KEYSTORE_PASSWORD -> a senha que voce digitou"
Write-Host "  3. ANDROID_KEY_ALIAS         -> $alias"
Write-Host "  4. ANDROID_KEY_PASSWORD      -> a mesma senha que voce digitou"
Write-Host "`nSHA-256 (para assetlinks.json / Google Play):" -ForegroundColor Cyan
keytool -list -v -keystore $ksPath -alias $alias | Select-String 'SHA256:'
