# Değişiklik Günlüğü

Tüm önemli değişiklikler bu dosyada tutulur. Sürümler [SemVer](https://semver.org/lang/tr/) ile numaralandırılır.

## [1.1.0] - 2026-12-04

### Eklenen

- `middleware.ClientIP`: güvenilir proxy CIDR/IP listesiyle istemci adresini çözer. `X-Forwarded-For` (veya özel `Header`) yalnızca doğrudan eş güvenilirse okunur; zincir sağdan sola yürünür ve ilk güvenilmeyen adres seçilir. IPv4, IPv6, port ve tırnaklı değerler desteklenir.
- `middleware.ClientIPFrom` ve `ClientIPConfig`; geçersiz başlık/proxy yapılandırması yapıcıda hata döner.
- `ClientIPKey` artık `ClientIP` middleware'inin çözdüğü adresi otomatik kullanır; `RateLimiter` ters proxy arkasında ek yapılandırma olmadan doğru anahtarı kullanır.
- README dosyaları İngilizce, Türkçe, Almanca, İspanyolca, Fransızca, Japonca ve Basitleştirilmiş Çince olarak ayrıldı.

### Değişen

- `Version` sabiti `1.1.0` oldu.
- Güvenlik ve davranış belgelerindeki kişisel iletişim bilgileri kaldırıldı; güvenlik bildirimleri GitHub Security Advisories'e yönlendirildi.
- `ClientIP` için tablo testleri, yapılandırma hataları, IPv6/port senaryoları ve `ClientIPKey` entegrasyon testleri eklendi.

## [1.0.0] - 2026-12-04

Bracket'in ilk kamuya açık sürümü. MIT lisanslı, sıfır bağımlılıklı ve yalnızca Go standart kütüphanesi üzerine kurulu genel amaçlı bir web framework'ü.

### HTTP çekirdeği

- Statik, `{id}` ve `{path...}` rotaları; route grupları ve route-level middleware.
- Adlandırılmış rotalar, `urls_gen.go` ve `http.PathFor` ile derleme zamanı URL üretimi.
- JSON, string, byte, stream, download ve Range destekli `SendContent` yanıtları.
- Çerez yardımcıları, statik dosya servisi, güvenli sunucu zaman aşımları ve graceful shutdown.
- Server-Sent Events (`Context.EventStream`) ve RFC 6455 sunucu tarafı WebSocket (`github.com/Toolifya/bracket/websocket`).
- İstek gövdesi sınırları, güvenli statik servis ve `http.ResponseWriter.Hijack`.

### Binding ve doğrulama

- `BindJSON`, `BindForm`, `BindQuery`.
- Multipart form ve dosya yükleme (`FormFile`, `FormFiles`).
- Üretilen doğrulama kuralları: `required`, `min/max`, `email`, `url`, `uuid`, `gt/lt`, `eqfield/nefield`, iç içe struct, slice/map/pointer.
- `400`, `413`, `415` ve `422` hata eşlemesi.
- Global ve rota bazlı gövde sınırları.

### Middleware

- `Logger`, `RequestID`, `SecureHeaders`.
- Oturum tabanlı `CSRF`.
- Bellek veya SQL store ile `RateLimiter`; `429` ve `Retry-After`.
- `CORS`, `Timeout`, `BodyLimit`.
- Takılabilir codec mimarisiyle `Compress` (gzip/deflate).
- Süreli imzalı URL doğrulaması için `SignedURL`.

### Auth ve session

- PBKDF2-HMAC-SHA256 parola hashleme.
- HMAC-SHA256 imzalı token'lar ve imzalı URL'ler.
- `User`, roller, claim'ler ve üretilen politikalar.
- Bellek ve SQL session store'ları, flash mesajları.

### Veri ve altyapı

- `database/sql` bağlantı yönetimi, SQL builder'ları, JOIN/GROUP BY/HAVING, filtreler ve sayfalama.
- Migration runner ve `MigrateFromEnv`.
- Bellek/SQL TTL cache, single-flight `GetOrLoad` ve `DeletePrefix`.
- `os.Root` tabanlı storage; `Stat` ve `OpenSeeker` ile Range destekli medya.
- Dosya/SQL queue, retry/backoff, dead-letter, eşzamanlı worker ve cron kuyruğu.
- RFC 5322 mail, memory/SMTP sürücüleri.
- Tipli event dispatcher, cron scheduler ve console komutları.

### Medya ve görseller

- `imaging.Detect` ve PNG küçük resim.
- `imaging.ThumbnailJPEG`, kalite kontrolü ve saydamlık dönüşümü.
- 50 milyon piksel güvenlik sınırı.
- İmzalı medya URL'leri.

### Gözlemlenebilirlik

- Prometheus uyumlu HTTP metrikleri.
- W3C `traceparent` tabanlı tracing.
- `RequestID` ve yapılandırılabilir `slog` logger.

### Kod üretimi ve araçlar

- `bracket generate`: route, URL, container, config, validation, form binding, migration, command, schedule, policy, view ve event üretimi.
- `bracket generate -check` ile CI bayatlık denetimi.
- `bracket new` ile iskele proje; `bracket serve` ile geliştirme sunucusu.
- `bracket.Module` ve `bracket.Version` sabitleri.

### Açık kaynak

- MIT lisansı, katkı rehberi, güvenlik politikası ve davranış kuralları.
- GitHub CI (format, vet, test, race, generator, docs, sıfır bağımlılık kontrolü), Pages ve Dependabot.
- Issue/PR şablonları, `Makefile`, `.editorconfig`, `.gitattributes`.
- İngilizce README özeti ve badge'ler; Türkçe ayrıntılı dokümantasyon.

### Güvenlik

- Sabit zamanlı imza ve token karşılaştırmaları.
- Güvenli cookie/session varsayılanları, CSRF koruması ve güvenlik başlıkları.
- Path traversal, CR/LF enjeksiyonu, body-limit ve WebSocket origin kontrolleri.
- Bağımlılık yüzeyi yok: `go list -m all` yalnızca `github.com/Toolifya/bracket` döner.

### Notlar

- Modül yolu `github.com/Toolifya/bracket`.
- Go 1.24 veya üstü gerekir.
- İlk kamu sürümü öncesi iç kilometre taşları [docs/internal-changelog.md](docs/internal-changelog.md) dosyasında korunur.
