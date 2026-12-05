# Değişiklik Günlüğü

Tüm önemli değişiklikler bu dosyada tutulur. Sürümler [SemVer](https://semver.org/lang/tr/) ile numaralandırılır.

## [Unreleased]

### Console

- `//bracket:command NAME -> @Controller.Method` biçiminde container komutları. Metot, `//bracket:provide` veya `//bracket:inject` ile kayıtlı bir tip üzerinden çözülür.
- Pakette en az bir container komutu varsa `CommandsWith(container *Container) []console.Command` üretilir; düz komutlar için mevcut `Commands` değişkeni korunur.

## [1.0.0] - 2026-12-04

Bracket'in ilk kamuya açık sürümü. MIT lisanslı, sıfır bağımlılıklı ve yalnızca Go standart kütüphanesi üzerine kurulu genel amaçlı bir web framework'ü.

### Güvenilir proxy ve çok dilli dokümantasyon

- `middleware.ClientIP`: güvenilir proxy CIDR/IP listesiyle istemci adresini çözer. `X-Forwarded-For` (veya özel `Header`) yalnızca doğrudan eş güvenilirse okunur; zincir sağdan sola yürünür ve ilk güvenilmeyen adres seçilir. IPv4, IPv6, port ve tırnaklı değerler desteklenir.
- `middleware.ClientIPFrom` ve `ClientIPConfig`; geçersiz başlık/proxy yapılandırması yapıcıda hata döner. `ClientIPKey` çözülen adresi otomatik kullanır, böylece `RateLimiter` ters proxy arkasında doğru anahtarla çalışır.
- README dosyaları İngilizce, Türkçe, Almanca, İspanyolca, Fransızca, Japonca ve Basitleştirilmiş Çince olarak ayrıldı.
- Eski framework karşılaştırmaları dokümantasyondan kaldırıldı; anlatım Go standart kütüphanesi, derleme zamanı ve sıfır bağımlılık eksenine taşındı. README’lere Go sürümü ve bağımlılık badge’leri eklendi.
- Güvenlik ve davranış belgelerindeki kişisel iletişim bilgileri kaldırıldı; güvenlik bildirimleri GitHub Security Advisories'e yönlendirildi.

### HTTP çekirdeği

- Statik, `{id}` ve `{path...}` rotaları; route grupları ve route-level middleware.
- Adlandırılmış rotalar, `urls_gen.go` ve `http.PathFor` ile derleme zamanı URL üretimi.
- JSON, string, byte, stream, download ve Range destekli `SendContent` yanıtları.
- Çerez yardımcıları, statik dosya servisi, güvenli sunucu zaman aşımları ve graceful shutdown.
- Server-Sent Events (`Context.EventStream`) ve RFC 6455 sunucu tarafı WebSocket (`github.com/Toolifya/bracket/websocket`).
- İstek gövdesi sınırları, güvenli statik servis ve `http.ResponseWriter.Hijack`.
- RFC 9457 uyumlu Problem Details: `http.Problem`, `http.ProblemHandler`, `http.NewProblem`, extension üyeleri ve doğrulama hataları için `errors` alanı.
- Sunucu tarafı uygulamalar için `http.HTMLErrorHandler`: kaçışlanmış HTML hata sayfası ve doğrulama alanları listesi.

### Binding ve doğrulama

- `BindJSON`, `BindForm`, `BindQuery`.
- Multipart form ve dosya yükleme (`FormFile`, `FormFiles`).
- Üretilen doğrulama kuralları: `required`, `min/max`, `email`, `url`, `uuid`, `gt/lt`, `eqfield/nefield`, iç içe struct, slice/map/pointer. Hata anahtarı önce `json`, sonra `form`, yoksa Go alan adıdır.
- `400`, `413`, `415` ve `422` hata eşlemesi.
- Global ve rota bazlı gövde sınırları.

### Middleware

- `Logger`, `RequestID`, `SecureHeaders`.
- Oturum tabanlı `CSRF`; `CSRFWith` ve `Except` ile yol/önek muafiyeti (örnek: `/api/*`).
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
- `@Controller.Method` route sözdizimi: `//bracket:provide` veya `//bracket:inject` ile container'daki controller'a bağlanır. Pakette DI handler varsa `RegisterRoutesWith(router, container)` üretilir; `RegisterRoutes` mevcut çağrılar için container'ı kendisi kurar.
- `bracket generate -check` ile CI bayatlık denetimi.
- `bracket new` Vite benzeri etkileşimli proje oluşturucu: proje adı, modül yolu ve `minimal`/`api`/`web` şablonu sorar. Dizin verilirse etkileşimsiz çalışır. `bracket serve` geliştirme sunucusu sağlar. Üretilen `go:generate` zinciri önce `go mod download` çalıştırır, böylece yayınlanmış modülle oluşturulan projelerde `go.sum` hazır olur.
- `bracket.Module` ve `bracket.Version` sabitleri.

### Açık kaynak

- MIT lisansı, katkı rehberi, güvenlik politikası ve davranış kuralları.
- GitHub CI (format, vet, test, race, generator, docs, sıfır bağımlılık kontrolü), Pages ve Dependabot.
- Issue/PR şablonları, `Makefile`, `.editorconfig`, `.gitattributes`.
- Statik dokümantasyon sayfasına dil seçici eklendi: tüm diller aynı sidebar ve bölüm yapısını paylaşır; Türkçe sayfa en ayrıntılı sürümdür.
- İngilizce README özeti ve badge'ler; Türkçe ayrıntılı dokümantasyon.

### Güvenlik

- Sabit zamanlı imza ve token karşılaştırmaları.
- Güvenli cookie/session varsayılanları, CSRF koruması ve güvenlik başlıkları.
- Path traversal, CR/LF enjeksiyonu, body-limit ve WebSocket origin kontrolleri.
- Bağımlılık yüzeyi yok: `go list -m all` yalnızca `github.com/Toolifya/bracket` döner.

### Notlar

- Modül yolu `github.com/Toolifya/bracket`.
- `Version` sabiti `1.0.0`.
- Go 1.24 veya üstü gerekir.
- İlk kamu sürümü öncesi iç kilometre taşları [docs/internal-changelog.md](docs/internal-changelog.md) dosyasında korunur.
