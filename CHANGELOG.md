# Değişiklik Günlüğü

Tüm önemli değişiklikler bu dosyada tutulur. Sürümler [SemVer](https://semver.org/lang/tr/) ile numaralandırılır.

## [Yayınlanmadı]

### Eklenen

- `bracket routes [-json] [dir]`: projedeki `//bracket:route` bildirimlerini tablo veya JSON olarak listeler.
- `bracket doctor [dir]`: Go toolchain'ini, `go.mod` modül/go sürümünü ve üretilen dosyaların güncelliğini denetler.
- `//bracket:model`: struct'lar için `models_gen.go` üretir; `<Name>Columns` sabiti, `Scan<Name>` ve `Scan<Name>Slice` fonksiyonlarıyla kolon sırasına göre tip güvenli tarama sağlar.
- HTTP yardımcıları: generic `http.Page[T]` / `NewPage`, `Context.NotModified` (ETag ve 304) ve `middleware.CacheControl` (Cache-Control başlığı).

### Performans

- `Kernel` middleware zincirini ilk istekte bir kez kurup önbelleğe alır; istek başına closure allocation'ı kaldırıldı (5 middleware için 6 alloc → 0).
- `database.Rebind`, `Question`/`Backtick` dialect'lerinde sorguyu taramadan döndürür (SQLite/MySQL sorgularında ~780 ns → ~9 ns).
- `RequestID` kimlikleri toplu `crypto/rand` tamponundan üretilir (~250 ns → ~170 ns).
- `Context` ve `ResponseWriter` tek allocation'da tutulur (istek başına 2 → 1).
- `Context.JSON` havuzlanmış buffer + encoder kullanır (5 → 4 allocation).
- `DecodeJSON`/`BindJSON` sıcak yolunda `boundedReader` havuzlanır ve trailing kontrolü allocation yapmaz (13 → 12 allocation).
- `Compress` `Accept-Encoding` negotiation'ı map ve `strings.Split` kullanmadan, 0 allocation ile çalışır (gzip yanıt yolu 30 → 22 allocation).

### Güvenlik

- `database.Update` sütun doğrulaması sıkılaştırıldı: `Set`/`Increment`/`Decrement` sütunları ayrı tutulup `Build` sırasında katı tanımlayıcı kuralıyla doğrulanıyor. `"name = 'x', admin"` gibi `" = "` içeren sütun adları artık `ErrInvalidIdentifier` döndürür; önceki sürümlerde bu, UPDATE ifadesine ek atama enjekte edebiliyordu.
- `imaging.Thumbnail`/`ThumbnailJPEG` boyutları `image.DecodeConfig` ile decode'den önce doğrular; küçük ama dev boyut bildiren görseller `ErrImageTooLarge` döndürür. Seek edilemeyen girdiler `DefaultMaxImageBytes` ile sınırlı tamponlanır.
- `auth.SignURL`/`VerifyURL` bozuk yüzde kodlamalı query'yi `ErrMalformedURL` ile reddeder.
- `validation.URL` yalnızca `http`/`https` kabul eder ve userinfo'yu reddeder; `Context.Redirect` `javascript:`/`data:`/`vbscript:` ve kontrol karakterlerini reddeder; yeni `Context.RedirectLocal` yalnızca yerel yolları kabul eder.
- `Migrator.WithTable` geçersiz tablo adını `Up`/`Status` çağrılarında `ErrInvalidIdentifier` ile döndürür.
- `DefaultErrorHandler` 5xx yanıtlarında özel mesajı maskeleyip durum metnini döndürür; ayrıntı kernel tarafından loglanır.
- `cache.MemoryStore.Get` süresi dolmuş girdiyi silerken sürüm kontrolü yapar; araya giren taze değer silinmez.
- CSRF middleware TRACE metodunu güvenli metodlar listesinden çıkarır.
- `session.MemoryStore` `Purge` sunar ve her 256 kayıtta süresi dolmuş oturumları temizler.
- `Context.Text` biçimlendirme yapmadan düz metin yazar; `File.DetectContentType` bildirilen `text/html` türünü de `application/octet-stream`'e indirir.
- `bracket new -module` modül yolunu doğrular; `metrics` dokümanı endpoint'in kimlik doğrulaması olmadığını belirtir.

## [1.4.0] - 2026-12-05

### Eklenen

- `//bracket:listener EVENT -> @Controller.Method` container biçimi. Container listener içeren paketlerde `NewEvents()` yerine `NewEventsWith(container)` üretilir; tümü düz olan paketlerde mevcut `NewEvents()` korunur.
- `bracket new -template web` artık `//bracket:inject` bir `HomeController` ve `@HomeController.Index` route'u üretir; yeni projeler container tabanlı handler desenini ilk çalıştırmada gösterir. `/health` düz paket fonksiyonu olarak kalır.

### Veritabanı

- SQL builder'ları tamamlandı: `DISTINCT`, CTE (`With`), `UNION`/`UNION ALL`, `RIGHT`/`FULL JOIN`, `WhereNotIn`/`WhereBetween`/`WhereLike`, `FOR UPDATE`/`FOR SHARE`, upsert (`OnConflict`/`OnDuplicateKey`), `Returning` ve `Expr`.
- Yeni dialect'ler: `Backtick` (MySQL) ve `Bracket` (SQL Server); builder'lar tanımlayıcıları katı kuralla doğrular, `Quote` yalnızca ham SQL'de rezerve kelimeler için kullanılabilir.
- `database.Get` / `database.All` ile struct/skaler satır tarama (`db`/`json` etiketleri, gömülü struct, pointer ve `sql.Scanner` alanları).
- SQL store'ları: `NewSQLStoreWith` / `NewSQLRateLimitStoreWith` ile transaction uyumu; session/cache `Purge`, cache `Len`, rate limiter `Reset`.

### Güvenlik

- `CSRFConfig.Except` muafiyeti artık router ile aynı `path.Clean` kanonikleştirmesini uygular. `/api/../change` veya `%2e%2e` içeren istekler muaf önekle eşleşip korumalı handler'a CSRF'siz ulaşamaz. Etkilenen sürümler: v1.1.0–v1.3.0.

## [1.3.0] - 2026-12-05

### Eklenen

- `http.Context.FormFilesStream`: aynı alandaki her dosyayı `create(FileStream)` ile seçilen bir `io.Writer`'a akıtır ve `[]FileStream` döner. `FormFiles` gibi eksik alan veya multipart olmayan istekte boş liste döner; `maxBytes` her dosyaya ayrı uygulanır, `io.Closer` yazıcılar işlem sonunda kapatılır ve hata durumunda o ana kadar akıtılan dosyalar döner.
- `//bracket:schedule NAME CRON -> @Controller.Method` ve `//bracket:policy NAME -> @Controller.Method` container biçimleri. Container içeren paketlerde `SchedulesWith(container)` ve `PoliciesWith(container)` / `CheckPolicyWith(ctx, container, user, name)` üretilir; tümü düz olan paketlerde mevcut `Schedules`, `Policies` ve `CheckPolicy` korunur.

## [1.2.0] - 2026-12-05

### Eklenen

- `//bracket:command NAME -> @Controller.Method` biçiminde container komutları. Metot, `//bracket:provide` veya `//bracket:inject` ile kayıtlı bir tip üzerinden çözülür.
- Pakette en az bir container komutu varsa `CommandsWith(container *Container) []console.Command` üretilir; düz komutlar için mevcut `Commands` değişkeni korunur.
- `http.Context.FormFileStream`: multipart dosya yüklemelerini forma çözümlemeden doğrudan bir `io.Writer`'a akıtır; gövde tamamen bellekte önbelleğe alınmaz. `FileStream` alanları `Field`, `Filename`, `ContentType` ve `Size`'dır. `maxBytes` aşımı `ErrBodyTooLarge` (413), eksik alan `ErrFileNotFound` (400), desteklenmeyen içerik türü `415` ile eşlenir. Aynı istekte `FormFile`/`FormFiles` ile karıştırılmamalıdır.
- `http.ErrNilWriter` sentinel hatası.

## [1.1.1] - 2026-12-05

### Düzeltilen

- `bracket.Version` sabiti yayınlanan sürümle (`v1.1.1`) eşitlendi.
- `v1.0.0` (`b129cd3`) ve `v1.1.0` (`97003c4`) etiketleri geriye dönük olarak sabit tutuldu; yeni düzeltmeler `v1.1.1` ile yayınlanır.

## [1.1.0] - 2026-12-05

### Eklenen

- `@Controller.Method` route sözdizimi: `//bracket:provide` veya `//bracket:inject` ile container'daki controller'a bağlanır. Pakette DI handler varsa `RegisterRoutesWith(router, container)` üretilir; `RegisterRoutes` mevcut çağrılar için container'ı kendisi kurar.
- `http.HTMLErrorHandler`: kaçışlanmış HTML hata sayfası ve doğrulama alanları listesi.
- `CSRFWith(CSRFConfig{Except: []string{"/api/*"}})` ile tam yol veya önek tabanlı CSRF muafiyeti.
- Doğrulama hata anahtarı artık önce `json`, sonra `form` etiketi, yoksa Go alan adını kullanır. `required` olmayan alanlarda `min/max` davranışı dokümante edildi.
- `bracket new` etkileşimli proje oluşturucu: proje adı, modül yolu ve `minimal`/`api`/`web` şablonu. Üretilen `go:generate` zinciri `go mod download` çalıştırır; yayınlanmış modülle oluşturulan projelerde `go.sum` hazır olur.
- Statik dokümantasyona dil seçici ve tam sidebar/bölüm yapısına sahip İngilizce, Almanca, İspanyolca, Fransızca, Japonca ve Basitleştirilmiş Çince sayfalar eklendi.
- `StatusSeeOther`, `StatusTemporaryRedirect`, `StatusPermanentRedirect` ve `StatusPreconditionFailed` sabitleri.

### Değişen

- `Version` sabiti `1.1.0` oldu.
- Eski framework karşılaştırmaları dokümantasyondan kaldırıldı; anlatım Go standart kütüphanesi, derleme zamanı ve sıfır bağımlılık eksenine taşındı. README'lere Go sürümü ve bağımlılık badge'leri eklendi.
- GitHub deposu açıklaması, topic'leri, Discussions ve v1.1.0 release'i eklendi.

### Not

- `v1.0.0` etiketi geriye dönük olarak ilk yayınlanan içeriğe (Go modül proxy'sinin sunduğu sürüm) sabitlendi. Bu sürümdeki düzeltmeler yeni `v1.1.0` etiketiyle yayınlanır.

## [1.0.0] - 2026-12-04

Bracket'in ilk kamuya açık sürümü. MIT lisanslı, sıfır bağımlılıklı ve yalnızca Go standart kütüphanesi üzerine kurulu genel amaçlı bir web framework'ü.

### HTTP çekirdeği

- Statik, `{id}` ve `{path...}` rotaları; route grupları ve route-level middleware.
- Adlandırılmış rotalar, `urls_gen.go` ve `http.PathFor` ile derleme zamanı URL üretimi.
- JSON, string, byte, stream, download ve Range destekli `SendContent` yanıtları.
- Çerez yardımcıları, statik dosya servisi, güvenli sunucu zaman aşımları ve graceful shutdown.
- Server-Sent Events (`Context.EventStream`) ve RFC 6455 sunucu tarafı WebSocket (`github.com/Toolifya/bracket/websocket`).
- İstek gövdesi sınırları, güvenli statik servis ve `http.ResponseWriter.Hijack`.
- RFC 9457 uyumlu Problem Details: `http.Problem`, `http.ProblemHandler`, `http.NewProblem`, extension üyeleri ve doğrulama hataları için `errors` alanı.

### Binding ve doğrulama

- `BindJSON`, `BindForm`, `BindQuery`.
- Multipart form ve dosya yükleme (`FormFile`, `FormFiles`).
- Üretilen doğrulama kuralları: `required`, `min/max`, `email`, `url`, `uuid`, `gt/lt`, `eqfield/nefield`, iç içe struct, slice/map/pointer.
- `400`, `413`, `415` ve `422` hata eşlemesi.
- Global ve rota bazlı gövde sınırları.

### Middleware

- `Logger`, `RequestID`, `ClientIP`, `SecureHeaders`.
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
- `bracket new` ve `bracket serve` CLI komutları.
- `bracket.Module` ve `bracket.Version` sabitleri.

### Açık kaynak

- MIT lisansı, katkı rehberi, güvenlik politikası ve davranış kuralları.
- GitHub CI (format, vet, test, race, generator, docs, sıfır bağımlılık kontrolü), Pages ve Dependabot.
- Issue/PR şablonları, `Makefile`, `.editorconfig`, `.gitattributes`.
- README dosyaları İngilizce, Türkçe, Almanca, İspanyolca, Fransızca, Japonca ve Basitleştirilmiş Çince olarak ayrıldı.
- Güvenlik ve davranış belgelerindeki kişisel iletişim bilgileri kaldırıldı; güvenlik bildirimleri GitHub Security Advisories'e yönlendirildi.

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