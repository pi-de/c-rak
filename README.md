# NEX

NEX, TLS 1.3 üzerinden cihaz telemetrisi almak için geliştirilen hafif bir Go sunucusudur. Gelen veriler kendi frame/TLV formatıyla çözülür ve sunucu çıktısına yazdırılır.

> Not: Bu proje şu anda aktif geliştirme aşamasındadır. SQLite bağlantısı ve veritabanı modelleri hazırlanmıştır; telemetry öğelerinin henüz veritabanına kalıcı olarak yazılmadığına dikkat edin.

## Özellikler

- TLS 1.3 ile şifrelenmiş TCP sunucusu
- Cobra tabanlı `nex` CLI
- `0.0.0.0:255` varsayılan dinleme adresi
- GORM ve SQLite veri tabanı desteği
- 1 MB'a kadar payload taşıyan özel frame formatı
- Frame içinde birden fazla TLV telemetrisi
- Frame, TLV ve telemetry için birim testleri

## Gereksinimler

- Go 1.27.1 veya uyumlu bir sürüm
- Windows PowerShell
- OpenSSL
- SQLite için C derleyicisi (örneğin MinGW veya MSVC/C++ build tools)

## Kurulum

Projenin Go modülüne geçin:

```powershell
cd app
go mod download
go test ./...
```

## TLS Sertifikaları

Geliştirme amaçlı CA ve sunucu sertifikalarını oluşturmak için:

```powershell
cd ..
powershell -ExecutionPolicy Bypass -File .\install\tls.ps1
cd app
```

Script, proje kökünde değil çalıştırıldığı dizine göre `certs/` klasörü oluşturur. Varsayılan yapılandırmanın yolunu bulabilmesi için `certs/` klasörünü `app/` altında tutmak gerekir:

```text
app/
├── certs/
│   ├── ca.crt
│   ├── server.crt
│   └── server.key
└── internal/
    └── config/
        └── config.ini
```

Önerilen kullanım:

```powershell
cd app
New-Item -ItemType Directory -Force -Path certs | Out-Null
```

Ardından PowerShell scriptini `app/` dizininden de aynı biçimde çalıştırabilir veya mevcut `certs/` yapısını eşleşecek şekilde düzenleyebilirsiniz.

> Üretim ortamında, repoya özel anahtar eklemeyin ve güvenilir bir CA tarafından verilmiş sertifikalar kullanın.

## Yapılandırma

Ayarlar `app/internal/config/config.ini` dosyasından okunur:

```ini
[database]
path = data.db

[server]
host = 0.0.0.0
port = 255

[tls]
cert = certs/server.crt
key = certs/server.key
```

Tüm göreli yollar, `app/` çalışma dizinine göre çözülür. Uygulamayı bu dizinden çalıştırın:

```powershell
cd app
go run . run
```

Sunucu başarılı başlatıldığında SQLite veritabanını bağlar, migration işlemini çalıştırır ve TLS bağlantılarını bekler:

```text
Starting TLS server on 0.0.0.0:255
```

İstemciler TLS sunucu adına `localhost` kullanmalıdır. CA sertifikası `certs/ca.crt` dosyasıdır.

## CLI

```powershell
# Sunucuyu başlat
go run . run

# Sürümü görüntüle
go run . version
```

Derlenmiş çalıştırılabilir dosya:

```powershell
go build -o nex.exe .
.\nex.exe run
.\nex.exe version
```

## Ağ Protokolü

Bağlantılar TLS 1.3 üzerinden kurulmalıdır. Sunucu bir frame okuduktan sonra telemetry payload'ını TLV öğelerine ayırır.

### Frame Formatı

Tüm çok baytlı sayısal alanlar büyük-endian biçimdedir.

| Alan | Boyut | Açıklama |
|---|---:|---|
| Magic | 2 bayt | `0x4E58` (`NX`) |
| Version | 1 bayt | `1` |
| Type | 1 bayt | `1`: Telemetry, `2`: ACK, `3`: Error |
| Flags | 2 bayt | Şimdilik yalnızca compression flag'i tanımlı |
| Payload length | 4 bayt | Payload bayt sayısı |
| Payload | Değişken | En fazla 1.048.576 bayt |

Frame header boyutu 10 bayttır.

### TLV Formatı

Bir telemetry payload'ı sıralı TLV öğeleri içerir.

| Alan | Boyut | Açıklama |
|---|---:|---|
| Type | 2 bayt | Telemetry türü |
| Length | 4 bayt | Value alanının bayt sayısı |
| Value | Değişken | Ham telemetri değeri |

TLV bayt uzunluğu: `6 + value.length`

Örnek:

```text
Type=1, Length=4, Value=[00 00 00 64]
Type=2, Length=10, Value="device-01"
```

Sunucu şu anda alınan öğeleri konsola yazdırır:

```text
Type: 1
Value: 00000064
Type: 2
Value: device-01
```

## Testler

```powershell
cd app
go test ./...
```

Frame encoding/decoding, frame okuyucu, TLV encoding/decoding ve telemetry işlemleri için testler bulunur.

## Proje Yapısı

```text
app/
├── main.go                     # Uygulama giriş noktası
├── internal/
│   ├── app/                    # Uygulama bağımlılıkları
│   ├── cli/                    # Cobra komutları
│   ├── config/                 # INI yapılandırması
│   ├── database/               # GORM ve SQLite modelleri
│   ├── proto/frame/            # Frame encode/decode/reader
│   ├── proto/tlv/              # TLV encode/decode
│   ├── security/tls/           # TLS listener ve dial yardımcıları
│   └── server/                 # TCP sunucu ve bağlantı işleyicisi
install/
└── tls.ps1                     # Geliştirme sertifikası oluşturucu
```

## Lisans

Bu proje GNU General Public License v3.0 ile lisanslanmıştır. Ayrıntılar için [LICENSE](https://github.com/pi-de/c-rak/blob/main/LICENSE) dosyasına bakın.

