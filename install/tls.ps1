
New-Item -ItemType Directory -Force -Path certs | Out-Null

# CA private key ve sertifikası
openssl req -x509 -newkey rsa:4096 `
  -keyout certs/ca.key `
  -out certs/ca.crt `
  -days 3650 -nodes `
  -subj "/CN=NEX Development CA"

# Server private key
openssl genrsa -out certs/server.key 4096

# Server CSR
openssl req -new `
  -key certs/server.key `
  -out certs/server.csr `
  -subj "/CN=localhost"

# SAN yapılandırması
@"
subjectAltName = DNS:localhost,IP:127.0.0.1
extendedKeyUsage = serverAuth
keyUsage = digitalSignature,keyEncipherment
"@ | Set-Content certs/server.ext

# Server sertifikasını CA ile imzala
openssl x509 -req `
  -in certs/server.csr `
  -CA certs/ca.crt `
  -CAkey certs/ca.key `
  -CAcreateserial `
  -out certs/server.crt `
  -days 365 `
  -sha256 `
  -extfile certs/server.ext

Write-Host "NEX TLS certificates created successfully."
