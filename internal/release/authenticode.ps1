# Run on a clean Windows host against the extracted executable.
param([Parameter(Mandatory)][string]$Executable)
$ErrorActionPreference = 'Stop'
$signature = Get-AuthenticodeSignature -LiteralPath $Executable
if ($signature.Status -ne 'Valid' -or $signature.SignatureType -ne 'Authenticode') {
    throw "Invalid Authenticode signature ($($signature.Status))"
}
$publisher = $signature.SignerCertificate.GetNameInfo(
    [System.Security.Cryptography.X509Certificates.X509NameType]::SimpleName, $false)
if ($publisher -cne 'SignPath Foundation') {
    throw "Unexpected Windows publisher: $publisher"
}
if ($null -eq $signature.TimeStamperCertificate) {
    throw 'Missing trusted timestamp'
}
Write-Output "Verified $publisher, certificate $($signature.SignerCertificate.Thumbprint)"
