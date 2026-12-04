# Internal pre-release changelog

> This file preserves the internal development milestones before the first
> public release. The first public release was **v1.0.0**; the current release
> line is **v1.1.0**. See the root [CHANGELOG.md](../CHANGELOG.md) for public
> release notes. Version numbers below are internal pre-release milestones and
> were never published as independent releases.

Aşağıdaki kayıtlar ilk kamu sürümü öncesi iç geliştirme geçmişini korur.

## [1.29.0] - 2026-12-04

### Eklenen

- Proje MIT lisansıyla açık kaynağa hazırlandı: `LICENSE`, `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`.
- GitHub iş akışları: CI (format, vet, test, race, generator, docs, bağımlılık kontrolü), issue/PR şablonları ve Dependabot.
- `Makefile`, `.editorconfig`, `.gitattributes` ve genişletilmiş `.gitignore`.
- README'ye İngilizce genel bakış, kurulum, hızlı örnek, badge'ler ve katkı/güvenlik bağlantıları eklendi.

### Değişen

- Modül yolu `bracket` → **`github.com/Toolifya/bracket`** olarak değiştirildi. Tüm import'lar, generator çıktıları, scaffold şablonları, test geçici modülleri ve dokümantasyon güncellendi.
- `bracket.Module` sabiti eklendi; `bracket new` ve `go.mod` şablonu artık bunu kullanıyor.
- `bracket new`, yerel bir depo bulamadığında `replace` yerine yayınlanmış modülü `require` eden bir proje üretir; `go install` ile kullanım artık çalışır.
- `Version` sabiti `1.29.0` oldu.
- SMTP testindeki yarış/flake giderildi; fake sunucu `QUIT` sonrası bağlantıyı düzgün kapatıyor.

### Not

- Bu, projenin ilk genel açık kaynak sürümüdür. Daha önce `bracket` modül yoluyla deneyen kullanıcılar için import yolu değişikliği kırıcıdır; yayınlanmış bir sürüm tüketilmediği için major sürüm artırılmadı.

## [1.28.0] - 2026-12-04

### Eklenen

- `//bracket:route ... name=ad` sözdizimi: adlandırılmış rotalar için `urls_gen.go` üretilir. Adlar `[A-Za-z][A-Za-z0-9_.-]*` biçiminde, paket içinde tekil ve metot adına çevrilebilir olmalıdır; yinelenen ad veya metot çakışması üretim hatasıdır.
- `urls_gen.go` içinde `type URLs struct{}` ve PascalCase path metotları üretilir. Parametre adları rota deseninden türetilir; Go anahtar sözcükleri ve geçersiz adlar düzeltilir. Adlandırılmış rota yoksa dosya üretilmez ve varsa eski dosya silinir.
- `http.PathFor(pattern, params...)`: tek segmentleri `url.PathEscape`, catch-all değerlerini segment segment kaçışlayarak path üretir. Eksik/fazla parametre programlama hatası olarak panic eder.

### Değişen

- `Version` sabiti `1.28.0` oldu.
- Örnek uygulamaya `health`, `user.show`, `file` ve `media` rota adları eklendi; `Sign` handler'ı `URLs{}.Media(...)` kullanır.
- Generator `Result` ve CLI çıktısı `urls_gen.go` durumunu/bayatlığını raporlar.
- API uyumluluk golden'ı `URLs` sözleşmesini içerecek şekilde güncellendi.

## [1.27.0] - 2026-12-04

### Eklenen

- `bracket/websocket`: RFC 6455 sunucu tarafı WebSocket. `Upgrader.Upgrade` HTTP/1.1 el sıkışmasını doğrular, `Sec-WebSocket-Accept` üretir ve bağlantıyı devralır.
- `Conn.ReadMessage` metin, binary, parçalı mesaj, ping/pong ve close çerçevelerini yönetir; metin UTF-8 doğrulaması yapar. `WriteMessage`, `WriteText`, `WriteBinary`, `WritePing` ve `WritePong` eklendi.
- `Upgrader.ReadLimit` (varsayılan 1 MiB), `Subprotocols` ve `CheckOrigin`; varsayılan origin politikası istek `Host`'u ile aynı host'u ister.
- `CloseError`, `ErrClosed`, `ErrProtocol`, `ErrReadLimit`, `ErrInvalidText`, `ErrControlTooLarge` ve `ErrInvalidCloseCode` tipli hataları eklendi.
- `http.ResponseWriter.Hijack` eklendi; yanıt `101 Switching Protocols` olarak işaretlenir, böylece hijack sonrası kernel hata gövdesi yazmaz. `http.StatusSwitchingProtocols` sabiti eklendi.

### Değişen

- `Version` sabiti `1.27.0` oldu.
- `Compress` hijack'i devreder; WebSocket yanıtları sıkıştırılmaz.
- Örnek uygulamaya `GET /ws` echo endpoint'i eklendi; örnek testi gerçek TCP el sıkışması, echo ve close akışını `Compress` üzerinden doğrular.

## [1.26.0] - 2026-12-04

### Eklenen

- `auth.SignURL`, `auth.VerifyURL` ve `auth.VerifyURLAt`: yola `exp` ve `sig` query parametreleri ekleyerek süreli medya URL'leri üretir ve doğrular. İmza kaçışlanmış yol ile kanonik query string üzerindedir; mevcut query parametreleri korunur ve imzaya dahil edilir. `ttl <= 0` süresiz URL üretir.
- `auth.ErrEmptyURLSecret`, `auth.ErrMalformedURL`, `auth.ErrInvalidURLSignature` ve `auth.ErrExpiredURL` tipli hataları eklendi.
- `middleware.SignedURL(secret)` ve `SignedURLWith(SignedURLConfig)`: medya gruplarını yalnızca geçerli imzalı URL'lerle açar. Eksik, kurcalanmış veya süresi dolmuş imzalar ayrıntı sızdırmadan `403`, boş secret `500` üretir.
- Örnek uygulamaya `/sign` ve `requireSignedURL` korumalı `/media/{path...}` rotaları eklendi.

### Değişen

- `Version` sabiti `1.26.0` oldu.
- `auth` URL imza testleri yol/query korumasını, kurcalamayı, süre aşımını, süresiz URL'leri, fragment davranışını ve mutlak hedefleri kapsar.
- `SignedURL` testleri geçerli imzayı, eksik/kurcalanmış/süresi dolmuş istekleri, boş secret'ı ve nil context'i; örnek testi `/sign` → `/media/{path...}` akışını kapsar.

## [1.25.0] - 2026-12-04

### Eklenen

- `middleware.BodyLimit(maxBytes)`: istek gövdesini bayt cinsinden sınırlar. `Content-Length` aşımı handler çalışmadan `413` döner; bilinmeyen veya yanlış bildirilmiş uzunluktaki gövdeler okuma sırasında `http.ErrBodyTooLarge` üretir.
- Sınır tam baytında gövde sorunsuz EOF'a ulaşır; fazladan bayt okuma reddedilir. Pozitif olmayan sınır middleware'i devre dışı bırakır.
- `BindJSON`/`BindForm` kendi varsayılan sınırlarını korur; `BodyLimit` bunların üzerine ek bir üst sınır koyar.

### Değişen

- `Version` sabiti `1.25.0` oldu.
- Örnek uygulamanın middleware zincirine 10 MiB `BodyLimit` eklendi.
- `BodyLimit` testleri tam sınır, `Content-Length` aşımı, chunked/yanlış uzunluk, `BindJSON` entegrasyonu, devre dışı bırakma, gövdesiz istek, `Close` devri ve nil context durumlarını kapsar.

## [1.24.0] - 2026-12-04

### Eklenen

- `imaging.ThumbnailJPEG`: aynı en-boy oranı koruyan ölçekleme yolunu kullanarak JPEG küçük resim üretir; `quality` 1-100 arasıdır, `0` için `DefaultJPEGQuality` (85) kullanılır.
- `imaging.DefaultJPEGQuality` ve `imaging.ErrInvalidQuality` eklendi.
- Saydam pikseller JPEG'de alfa olmadığı için beyaz zemine yerleştirilir; opak görseller ek kopya oluşturmadan kodlanır.
- PNG ve JPEG yolları ortak `thumbnailImage` decode/ölçekleme fonksiyonunu paylaşır.

### Değişen

- `Version` sabiti `1.24.0` oldu.
- `imaging` benchmark'larına JPEG varyantı eklendi.

## [1.23.0] - 2026-12-04

### Eklenen

- `http.Context.EventStream`: `text/event-stream` yanıtı başlatır; `Send`, `SendWithID`, `Comment` ve `Retry` ile SSE olayları yazılır.
- `string`, `[]byte` ve `json.RawMessage` ham; diğer değerler JSON olarak kodlanır. Çok satırlı veriler `data:` satırlarına bölünür ve her olay flush edilir.
- `EventStream` eşzamanlı yazıma uygundur; yazımlar mutex ile serileştirilir.
- `http.ErrResponseStarted`, `http.ErrNilEventStream` ve `http.ErrInvalidEvent` hataları eklendi.
- Örnek uygulamaya `/stream` SSE endpoint'i eklendi.

### Değişen

- `Version` sabiti `1.23.0` oldu.
- `Compress` middleware'i `Context.EventStream` yanıtlarını sıkıştırmaz.

## [1.22.1] - 2026-12-04

### Performans

- `middleware.Gzip`/`Deflate` codec'leri writer'ları `sync.Pool` ile yeniden kullanır; önceki sürüm her istekte yeni bir gzip writer (~1 MB) ayırıyordu.
  - Go benchmark: `/health` gzip **386 µs → ~12 µs**, **1,06 MB → ~3 KB**, 44 → 30 alloc/op.
  - bombardier: `/health` + gzip **3.459 → ~31.000 req/s** (gzip'siz baseline ~35.800 req/s).
- Pool'lanan writer, kapatılırken `Reset(io.Discard)` ile eski yanıt yazıcısına olan referansı bırakır.

## [1.22.0] - 2026-12-04

### Eklenen

- `storage.Statter` ve `storage.Seeker`: `Local` artık `Stat` ve `OpenSeeker` sunar. `OpenSeeker` `io.ReadSeekCloser` döndürür; `http.Context.SendContent` ile Range/seek destekli medya servisi yapılabilir.
- `Disk` arayüzü değişmedi; yeni yetenekler opsiyonel arayüzlerle keşfedilir.

### Değişen

- `Version` sabiti `1.22.0` oldu.
- `storage` testleri `SendContent` ile 206 Range akışını uçtan uca doğrular.

## [1.21.0] - 2026-12-04

### Eklenen

- `middleware.Compressor` ve `middleware.CompressedWriter`: takılabilir sıkıştırma codec'i. Framework hiçbir codec kütüphanesi import etmez; uygulama Brotli gibi bir encoder'ı adaptörle bağlar.
- `middleware.Gzip(level)` ve `middleware.Deflate(level)`: yerleşik codec'ler.
- `CompressWith(CompressConfig{Compressors: ...})`: `Accept-Encoding` kalite değerlerine (`q`, `*`, açık `q=0`) göre sunucu tercih sırasıyla codec müzakeresi.

### Değişen

- `Version` sabiti `1.21.0` oldu.
- Varsayılan `Compress()` davranışı değişmedi (gzip).

### Notlar

- Go standart kütüphanesinde Brotli yoktur. "Sıfır bağımlılık" korunarak Brotli, uygulamanın `Compressor` arayüzünü uygulamasıyla `br` olarak sunulur; framework brotli kodu içermez.

## [1.20.0] - 2026-12-04

### Eklenen

- `middleware.Compress`/`CompressWith`: `Accept-Encoding`'e göre gzip. Metin/JSON/JS/XML/SVG sıkıştırır; ikili içerik, Range, HEAD, 204/304, SSE ve zaten kodlanmış yanıtları atlar. `Content-Length` kaldırılır, `Vary: Accept-Encoding` eklenir.
- `http.Context.OnFinish`: yanıt tamamlandıktan sonra (panic recovery ve hata yönetimi dahil) çalışan finalizer'lar; ters sırada çalışır ve hataları loglanır.
- `Kernel`, finalizer'ları hata/panic sonrasında çalıştırır; `Compress` gzip writer'ını `OnFinish` ile kapatır, böylece panik yanıtları da geçerli gzip olarak gider.

### Değişen

- `Version` sabiti `1.20.0` oldu.
- `examples/hello` kernel zincirine `Compress()` eklendi.

## [1.19.0] - 2026-12-04

### Eklenen

- `Context.SendContent(name, modTime, io.ReadSeeker)`: Range, HEAD, Last-Modified ve koşullu istekleri destekleyen içerik servisi; uygulama dosyayı kendisi açar/kapatır.
- `cache.PrefixStore` ve `DeletePrefix`: bellek ve SQL store'larında önekle anahtar silme. LIKE jokerleri kaçırılır; desteklemeyen store `ErrUnsupported` döner.
- `http.StatusPartialContent` (206).

### Değişen

- `Version` sabiti `1.19.0` oldu.

## [1.18.0] - 2026-12-04

### Eklenen

- `cache.Loader` ve `GetOrLoad[T]`: tek uçuşlu (single-flight) cache doldurma. Eşzamanlı ıskalamalar tek yükleme paylaşır; hatalar cache'lenmez ve cache yazma hatası isteği düşürmez.
- Üretilen `views_gen.go` artık `NewViewsWith(options ...view.Option)` sunar; `view.WithFuncs` ile şablon fonksiyonları eklenebilir. `NewViews()` geriye dönük uyumludur.
- `NewViewsWith` rezerve ad olarak doğrulanır.

### Değişen

- `Version` sabiti `1.18.0` oldu.
- `generated_api.txt` yeni `NewViewsWith` imzasını içerir.

## [1.17.0] - 2026-12-04

### Eklenen

- `auth.SignToken`/`VerifyToken`/`VerifyTokenAt`: HMAC-SHA256 imzalı, süreli token'lar; `exp`/`iat` rezerve claim'ler, sabit zamanlı doğrulama ve tipli hatalar (`ErrExpiredToken`, `ErrInvalidToken`, `ErrMalformedToken`).
- `middleware.Timeout`: isteğe context deadline ekler; `context.DeadlineExceeded` `504`'e eşlenir.
- `database.Page`/`NewPage` ve `SelectBuilder.Paginate`: normalize edilmiş 1-tabanlı sayfalama (varsayılan 20, üst sınır 100).
- `http.StatusGatewayTimeout` (504).

### Değişen

- `Version` sabiti `1.17.0` oldu.
- `AsError`, `context.DeadlineExceeded` hatasını `504` olarak eşler.
- `examples/hello` kernel zincirine `Timeout(30s)` eklendi.

### Güvenlik

- Token imzası `hmac.Equal` ile sabit zamanlı karşılaştırılır; boş secret reddedilir. Secret en az 32 rastgele bayt olmalı ve uygulama sırrı olarak saklanmalıdır.

## [1.16.0] - 2026-12-04

### Eklenen

- `Context.BindQuery`: query string'i üretilen `BindForm` metoduyla tipli struct'a bağlar ve `Validate` çalıştırır; gövde okunmaz.
- `SelectBuilder` koşul yardımcıları: `WhereNe`, `WhereGt`, `WhereGte`, `WhereLt`, `WhereLte` ve `WhereContains`.
- `WhereContains`, LIKE joker karakterlerini (`%`, `_`, `!`) `ESCAPE '!'` ile kaçırır; kullanıcı girdisi aramayı genişletemez.
- `examples/hello` `GET /search` rotasıyla query binding'i gösterir.

### Değişen

- `Version` sabiti `1.16.0` oldu.

## [1.15.1] - 2026-12-04

### Performans

- `Router.Static` dizini artık router ömrü boyunca bir kez açıp yeniden kullanır; statik dosya servisi benchmark'ı ~35.7 µs → ~30.3 µs ve 33 → 30 alloc oldu.
- `imaging.Thumbnail` bilinear örnekleme için somut piksel erişimcisi seçer; piksel başına `color.Color` ayırması kalktı. 512→128 ölçekleme benchmark'ı ~13.8 ms → ~12.1 ms, **65.584 → 49 alloc**, ~2.54 MB → ~2.28 MB.
- Kapsamlı benchmark seti eklendi: JSON/form binding, statik servis, oturum, rate limiter, metrics, tracing, SQL builder, validation, imaging ve view render.

### Değişen

- `Version` sabiti `1.15.1` oldu.

## [1.15.0] - 2026-12-04

### Eklenen

- Oturum flash mesajları: `Session.Flash`, `GetFlash` ve `Flashes`; middleware değerleri yalnızca bir sonraki isteğe taşır.
- `queue.Cron`: beş alanlı cron ifadesini `scheduler` ile ayrıştırır; `PushIfDue` ve `Task` ile kuyruğa iş atar.
- `database.MigrateFromEnv`: `DATABASE_DRIVER`, `DATABASE_DSN` ve `DATABASE_DIALECT` ile migration çalıştırır.
- `bracket new` artık `app` paketi ve `cmd/migrate` içeren çok paketli bir iskele üretir.
- `bracket serve -generate` artık `go generate ./...` çalıştırır (iç içe paketler dahil).

### Değişen

- `Version` sabiti `1.15.0` oldu.
- `bracket new` çıktısı `app/` ve `cmd/migrate/` içerir; talimatlar `go generate ./...` ve `go run ./cmd/migrate` kullanır.

### Güvenlik

- Flash verileri oturum verisiyle aynı JSON sınırlarına tabidir ve yalnızca bir sonraki istekte okunur; tüketilmeyen flash'lar sonraki istekte düşer.

## [1.14.0] - 2026-12-04

### Eklenen

- `bracket/tracing`: W3C Trace Context `traceparent` ayrıştırma/üretme, `SpanContext`, `New`, `NewSpan`, context taşıma ve `Middleware`.
- Middleware gelen izi sürdürür veya yeni iz başlatır; `X-Trace-ID` yanıt başlığını yazar (yapılandırılabilir/kapatılabilir).
- `examples/hello` kernel zincirine tracing middleware'i eklendi.

### Değişen

- `Version` sabiti `1.14.0` oldu.

### Güvenlik

- Geçersiz, sıfır kimlikli veya desteklenmeyen sürümlü `traceparent` değerleri reddedilir; yeni iz üretilir.

## [1.13.0] - 2026-12-04

### Eklenen

- `SelectBuilder.Join` ve `LeftJoin`: yapılandırılmış, tanımlayıcı doğrulamalı JOIN desteği.
- `SelectBuilder.GroupBy` ve `Having`: gruplama ve parametreli HAVING koşulları.
- `SelectRaw` ve `RawColumns`: `COUNT(...)` gibi güvenilir sabit ifadeler için açık kaçış kapısı; değerler hâlâ parametreli.

### Değişen

- `Version` sabiti `1.13.0` oldu.
- SQL sırası: JOIN → WHERE → GROUP BY → HAVING → ORDER BY → LIMIT/OFFSET.

### Güvenlik

- JOIN tablosu/sütunları ve GROUP BY sütunları katı tanımlayıcı kuralıyla doğrulanır. `SelectRaw`/`RawColumns` doğrulama yapmaz; yalnızca güvenilir sabit SQL ile kullanılmalıdır.

## [1.12.0] - 2026-12-04

### Eklenen

- `Context.Bytes`, `Context.Stream`, `Context.Download`: ham bayt, akış ve dosya indirme yanıtları; `Download` dosya adını başlık enjeksiyonuna karşı arındırır.
- `Context.Cookie`, `Context.SetCookie`, `Context.DeleteCookie`: istek çerezlerini okuma ve yanıt çerezlerini yönetme.
- `http.Cookie` tip alias'ı: handler'lar `net/http`'yi ayrıca import etmeden çerez oluşturabilir.
- `NoContent` artık nil context'te `ErrNilContext` döndürür.

### Değişen

- `Version` sabiti `1.12.0` oldu.

### Güvenlik

- `Download` dosya adındaki CR/LF, tırnak ve yol ayırıcıları temizlenir; `filename*` RFC 5987 biçiminde kodlanır.

## [1.11.0] - 2026-12-04

### Eklenen

- `bracket serve [-addr host:port] [-generate] [dir]`: hedef projede `go run .` çalıştırır, `-addr` değerini `ADDR` ve `BRACKET_ADDR` olarak dışa aktarır ve sinyalde çocuk süreci nazikçe durdurur.
- `queue.Worker.Run(ctx)`: boş kuyrukta `IdleDelay` (varsayılan 1 sn) bekleyerek sürekli çalışan worker döngüsü; iptalde `ctx.Err()` döner.
- `queue.Worker.IdleDelay` ve `queue.DefaultIdleDelay`.

### Değişen

- `Version` sabiti `1.11.0` oldu.
- `bracket serve` kullanım metni ve `bracket help` güncellendi.

### Güvenlik

- `serve` alt süreci context iptalinde önce `SIGINT` alır; `WaitDelay` (5 sn) içinde kapanmazsa zorla sonlandırılır.

## [1.10.0] - 2026-12-04

### Eklenen

- `Router.Static(prefix, dir)`: dizin tabanlı statik dosya servisi; `os.Root` ile yol kaçışı engellenir, dizin listelemesi kapalıdır, dizinler `index.html` sunar.
- `Router.StaticFS(prefix, fsys)`: `embed.FS` gibi dosya sistemlerinden statik servis; aynı ETag/Range/HEAD semantiği.
- Statik yanıtlar `ETag`, `Last-Modified`, `Range` ve koşullu istekleri (`304`) destekler; `HEAD` gövdesiz döner.
- `examples/hello` gömülü `public/` dizinini `/assets` altında sunar.

### Değişen

- `Version` sabiti `1.10.0` oldu.

### Güvenlik

- Disk statik servisi `os.Root` kullanır; `..` ve kök dışına çıkan sembolik bağlantılar `404` döner. Dizin listeleme yapılmaz.

## [1.9.0] - 2026-12-04

### Eklenen

- `bracket/metrics`: bağımlılıksız, eşzamanlı güvenli HTTP metrik registry'si ve Prometheus metin formatı.
- `http.Context.Route()`: eşleşen rotayı dışa açar; metrikler ham yol yerine rota desenini etiketler (kardinalite sınırlı).
- `metrics.Registry.Middleware` ve `metrics.Registry.Handler`: istek sayısı, süre histogramı ve uçuştaki istek gauge'ı üretir.
- `examples/hello` içinde `GET /metrics` ucu ve kernel zincirine metrik middleware'i.

### Değişen

- `Version` sabiti `1.9.0` oldu.
- Metrikler `http_requests_total`, `http_request_duration_seconds` ve `http_active_requests` adlarını kullanır; `DefaultBuckets` ile histogram sınırları özelleştirilebilir.

### Güvenlik

- `/metrics` ucu kimlik doğrulama/Yetkilendirme gerektirmeyen bir tanılama yüzeyidir; üretimde özel ağa veya korumalı bir rotaya alınmalıdır.
- Rota etiketi olarak eşleşen desen kullanılır; ham yol etiketlenerek seri patlaması engellenir.

## [1.8.0] - 2026-12-04

### Eklenen

- `queue.Worker` üstel backoff: `RetryDelay` taban, `MaxRetryDelay` tavan ve isteğe bağlı `Backoff(attempt, base)` fonksiyonu.
- `queue.Worker` dead-letter: `DeadLetterQueue`, `DeadLetterName` ve `OnDeadLetter`; tükenen veya bilinmeyen işler silinmek yerine ayrı kuyruğa taşınır.
- `queue.Worker.Concurrency`: N işi paralel işler; ölümcül hatada diğer goroutine'ler iptal edilir ve ilk hata döner.
- Worker testleri: backoff hesabı ve uygulanması, dead-letter adı/yükü, eşzamanlılık zirvesi ve iptal.

### Değişen

- `Version` sabiti `1.8.0` oldu.
- `Worker.Work`, `Concurrency` 1'den büyük olduğunda goroutine havuzu kullanır. `RetryDelay` artık her denemede iki katına çıkar (`MaxRetryDelay` ile sınırlanır).

### Güvenlik

- Backoff çarpımı taşmaya karşı `time.Duration` sınırında kesilir; dead-letter push'u başarısız olursa kaynak iş silinmez.

## [1.7.0] - 2026-12-04

### Eklenen

- `bracket/imaging`: yalnızca standart kütüphane ile `Detect` (boyut/format) ve `Thumbnail` (en-boy oranını koruyan, bilinear ölçekli PNG). 50 MP üzeri görseller `ErrImageTooLarge` ile reddedilir.
- `bracket new [-module path] [-replace dir] <dir>`: `go generate` ve `go run` ile hemen çalışan minimal proje iskelesi; `main.go`, `routes.go`, `handlers.go`, `.gitignore` ve README üretir.
- `RateLimitStore` arayüzü, `MemoryRateLimitStore` ve `SQLRateLimitStore` (sabit `rate_limits` tablosu, `Ensure`, çok süreçli paylaşım). `NewRateLimiterWithStore` ile özel store bağlanır.
- `RateLimiter.AllowContext`: store hatalarını çağırana iletir; middleware store hatasında `500`, kapasite dolduğunda `429` döner.
- `examples/hello` içinde `POST /uploads/gallery`: çoklu dosya yükleyip `imaging.Detect` ile boyut/format raporlar.

### Değişen

- `Version` sabiti `1.7.0` oldu.
- `RateLimiter` artık bir `RateLimitStore` üzerinde çalışır; `NewRateLimiter` geriye dönük uyumlu şekilde bellek store'u kullanır. `MaxEntries` yalnızca varsayılan bellek store'u için geçerlidir.
- `bracket new` varsayılan olarak en yakın `module bracket` go.mod'unu `replace` hedefi yapar; `BRACKET_ROOT` veya `-replace` ile değiştirilebilir.

### Güvenlik

- `imaging.Thumbnail` çözülen piksel sayısını sınırlar ve bilinmeyen biçimleri reddeder.
- `SQLRateLimitStore` sabit tablo adı ve parametreli sorgular kullanır; eşzamanlı ekleme yarışı bir kez yeniden denenir.
- `bracket new` hedef dizin doluysa dosya yazmaz.

## [1.6.0] - 2026-12-04

### Eklenen

- `multipart/form-data` desteği: `Context.BindForm`/`BindFormLimit` artık multipart gövdesindeki metin alanlarını da bağlar; ayrıştırılmış form `Request.MultipartForm` üzerinde önbelleğe alınır ve geçici dosya oluşmaz.
- `http.File` tipi ve `Context.FormFile`/`FormFiles`/`MultipartForm`/`ParseMultipartForm`: yüklenen dosyayı `Open`, `Bytes`, `DetectContentType` ve `Save` ile işler.
- Dosya adı arındırma (dizin ve kontrol karakterleri), `O_EXCL` ile üzerine yazmayan `Save` ve HTML'i etkisizleştiren `DetectContentType`.
- `ErrFileNotFound` ve `AsError` eşlemesi (`400`).
- `examples/hello` içinde `POST /uploads` ucu ve uçtan uca test.

### Değişen

- `Version` sabiti `1.6.0` oldu.
- `BindForm`/`BindFormLimit` için desteklenen içerik türü artık `application/x-www-form-urlencoded` veya `multipart/form-data`; diğer türler yine `415` döner.
- `ErrUnsupportedFormContentType` yalnızca bu iki form türü dışındaki içeriklerde döner.

### Güvenlik

- Multipart gövde aynı 10 MiB sınırına tabidir; `Content-Length` değerine güvenilmez, sınır okuma sırasında da uygulanır.
- `File.Filename` dizin ve kontrol karakterlerinden arındırılır; `Save` mevcut dosyanın üzerine yazmaz; `DetectContentType` `text/html` döndürmez. Dosya türü ve boyutu uygulama tarafından ayrıca doğrulanmalıdır.

## [1.5.0] - 2026-12-04

### Eklenen

- İç içe struct doğrulaması: `validate:"nested"` kuralı değer, pointer, slice ve slice-of-pointer alanlarda alt `Validate()` metodunu çağırır. Alt hatalar `validation.Collect` ile `address.city`, `items[0].name` biçiminde üst hataya birleştirilir.
- Yeni doğrulama kuralları: `url`, `uuid`, `gt=N`, `gte=N`, `lt=N`, `lte=N` ve aynı tür ailesindeki başka bir alanla karşılaştıran `eqfield=Alan` / `nefield=Alan`.
- `bracket/validation` runtime yardımcıları: `URL`, `UUID` ve alt doğrulama hatalarını önekleyen `Collect`.
- `examples/hello` içinde opsiyonel iç içe `Address` doğrulaması ve uçtan uca test.

### Değişen

- `Version` sabiti `1.5.0` oldu.
- `internal/validate` tarayıcısı, aynı pakette üretilecek `Validate` metotlarını ve mevcut elle yazılmış metotları iç içe tip olarak tanır.
- Nested slice alanlarında `min`/`max`/`len` uzunluk kuralları ile `nested` öğe doğrulaması birlikte kullanılabilir.

### Güvenlik

- `url` kuralı yalnızca scheme ve host içeren mutlak URL'leri kabul eder; `uuid` kanonik 8-4-4-4-12 biçimini doğrular. `eqfield`/`nefield` yalnızca aynı karşılaştırma ailesindeki alanlara izin verir.

## [1.4.0] - 2026-12-04

### Eklenen

- `http.ServerConfig`, `Kernel.ServerWith` ve `Kernel.Run`/`Kernel.RunWith`: güvenli varsayılan zaman aşımları (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`) ve context iptalinde uçuştaki istekleri bekleyen graceful shutdown.
- `Kernel.SetShutdownTimeout`: graceful shutdown için bekleme süresini yapılandırır (varsayılan `DefaultShutdownTimeout`, 5 saniye).
- `examples/hello` artık `signal.NotifyContext` ile `SIGINT`/`SIGTERM` yakalar ve `Kernel.Run` üzerinden temiz kapanır.

### Değişen

- `Version` sabiti `1.4.0` oldu.
- `Kernel.Server` artık `ReadTimeout` ve `WriteTimeout` de dolduran bir sunucu döndürür; tüm alanlar `ServerWith`/`ServerConfig` üzerinden özelleştirilebilir. `Server`, `ListenAndServe` ve `NewKernel` imzaları değişmedi.

### Güvenlik

- Varsayılan `ReadTimeout` ve `WriteTimeout`, yavaş istemci/gövde saldırılarının bağlantıları süresiz tutmasını engeller. Büyük yükleme veya akış (SSE/WebSocket) kullanan uygulamalar ilgili alanı `ServerConfig` ile açıkça ayarlamalıdır; negatif değer zaman aşımını kapatır.

## [1.3.0] - 2026-12-04

### Eklenen

- `form` struct etiketleri ve `bracket generate` tarafından üretilen `func (value *Type) BindForm(form url.Values) error` metotları; `bind_gen.go` üretimi, kaynak konumuyla doğrulama ve eski dosyanın silinmesi.
- `http.Context.BindForm` ve `BindFormLimit`: `application/x-www-form-urlencoded` gövdesi ile query parametrelerini birleştirir, gövde değerlerine öncelik verir ve 10 MiB varsayılan sınır uygular.
- `string`, `bool`, işaretli/işaretsiz tam sayılar, `float32`/`float64`, bu tiplerin yerel adlandırılmış karşılıkları, pointer ve slice bağlama; boş değerlerde sıfırlama, `NaN`/`Inf` reddi ve `validation.Errors` üretimi.
- `examples/hello` uygulamasına `POST /users/form` rotası ve uçtan uca form binding testi eklendi.
- Generator ve runtime için form binding birim, derleme ve hata yolu testleri.

### Değişen

- `Version` sabiti `1.3.0` oldu.
- `load.BindFile` ve `load.Generated`, `bind_gen.go` dosyasını tanır; `codegen.Scan` bu dosyayı tarama dışında tutar.
- README, DESIGN ve CHANGELOG form binding sözleşmesini, güvenlik sınırlarını ve kullanım sırasını belgeliyor.

### Güvenlik

- Form binding yalnızca gövde varsa `application/x-www-form-urlencoded` kabul eder; multipart/form-data ve dosya yükleme `415` döner.
- Gövde okuması Content-Length değerine güvenmeden sınırlanır; aşım `413`, bozuk query/gövde `400`, doğrulama hatası `422` olur.
- Form binding bir kimlik doğrulama veya yetkilendirme katmanı değildir; uçlar ayrıca `auth`, `session` veya policy middleware ile korunmalıdır.

## [1.2.0] - 2026-12-04

### Eklenen

- `middleware.NewCORS` ve `middleware.CORSConfig`: kesin origin allowlist'i veya `AllowOriginFunc`, yapılandırılabilir metotlar/başlıklar, credential ve expose-header desteği, en fazla 24 saatlik `MaxAge`.
- CORS preflight'ı `204` ile yanıtlar; origin, `Access-Control-Request-Method` ve `Access-Control-Request-Headers` değerlerini doğrular. Reddedilen preflight ayrıntı sızdırmadan `403` döner.
- Basit isteklerde origin eşleşirse `Access-Control-Allow-Origin`, credential/expose başlıkları ve gerekli `Vary` değerleri yazılır; eşleşmeyen origin için CORS başlığı üretilmez.
- `examples/hello` uygulamasına CORS middleware'i eklendi; preflight ve gerçek istek başlıkları test edilir.
- CORS doğrulama, preflight kabul/ret, wildcard, dinamik origin, `Vary` tekrarı, `MaxAge` sınırı ve nil context için testler.

### Değişen

- `Version` sabiti `1.2.0` oldu.
- README, DESIGN ve CHANGELOG CORS kullanım sırası, güvenlik sınırları ve yapılandırma kurallarını belgeliyor.

### Güvenlik

- CORS origin eşleşmesi kesindir; `X-Forwarded-For`'a benzer şekilde güvenilmeyen başlıklardan origin türetilmez.
- `*` origin'i credential ile birleştirilemez. Wildcard kullanılmadığında eşleşen origin yanıta yazılır ve `Vary: Origin` eklenir.
- CORS bir kimlik doğrulama/yetkilendirme katmanı değildir; API uçları ayrıca `auth`/`session`/`policy` ile korunmalıdır.

## [1.1.0] - 2026-12-04

### Eklenen

- `middleware.RequestID` ve `RequestIDWith`: doğrulanmış gelen `X-Request-ID`'yi korur, yoksa 16 rastgele bayttan kimlik üretir; değeri context local'ine ve yanıt başlığına yazar. `RequestIDFrom` ile okunur; `Logger` çıktısına `request_id` eklenir.
- `middleware.SecureHeaders` ve `SecureHeadersWith`: katı CSP, `nosniff`, `DENY`, `no-referrer` ve sınırlı `Permissions-Policy` varsayılanları; isteğe bağlı HSTS ve CR/LF değer reddi.
- `middleware.CSRF` ve `CSRFWith`: oturuma bağlı 32 baytlık senkronizasyon token'ı, `X-CSRF-Token`/`_csrf` doğrulaması, sabit zamanlı karşılaştırma, `CSRFToken` ve `RotateCSRFToken` yardımcıları. Oturum yoksa `ErrCSRFNoSession`.
- `middleware.NewRateLimiter` / `RateLimiter.Middleware`: mutex korumalı, sabit pencereli, `MaxEntries` ile sınırlı süreç içi hız sınırlayıcı; `X-RateLimit-*`, `429` ve `Retry-After` üretir. Varsayılan anahtar `ClientIPKey`'dir ve `X-Forwarded-For`'a güvenmez.
- `examples/hello` kernel zincirine `RequestID` ve `SecureHeaders` eklendi; örnek testte başlıklar doğrulanır.
- Yeni middleware'ler için tablo testleri, hata yolları ve eşzamanlılık testleri.

### Değişen

- `Version` sabiti `1.1.0` oldu.
- README ve DESIGN, güvenlik middleware'lerinin kullanım sırası, varsayılanları ve bilinçli sınırlarını belgeliyor.

### Güvenlik

- Session'a bağlı CSRF token'ı ve giriş sonrası rotasyon desteği eklendi.
- Güvenlik başlıkları için katı varsayılanlar ve HSTS opt-in sağlandı.
- İstek kimliği ve log korelasyonu eklendi; güvenilmeyen gelen kimlik değerleri doğrulanıyor.
- Bellek tüketimini sınırlayan, varsayılan olarak istemci IP'sine dayanan süreç içi hız sınırlayıcı eklendi.

## [internal 1.0.0] - 2026-12-04

### Eklenen

- `DefaultMaxJSONBodyBytes` (10 MiB), `Context.DecodeJSONLimit` ve `ErrBodyTooLarge`. JSON istek gövdeleri artık varsayılan olarak sınırlıdır.
- `StatusRequestEntityTooLarge` (413) ve gövde aşımı için istemciye ayrıntı sızdırmayan hata eşlemesi.
- `ErrNilContext`, `ErrNilRequest` ve `ErrNilBody` ile binding yardımcılarında tipli hata.
- `examples/hello` içinde cache, storage, mail, queue ve event akışlarını birlikte çalıştıran `POST /features` ucu.
- Router, bellek cache ve event dağıtımı için benchmark'lar.
- `TestGeneratedAPIBackwardCompatibility` ve `internal/codegen/testdata/generated_api.txt`: üretilen kodun dışa açık sözleşmesini donduran golden test.
- README'de sürümleme politikası, güvenlik denetimi sonuçları ve benchmark komutları.

### Değişen

- Kamu API'si ve üretilen kod sözleşmesi `v1.0.0` ile donduruldu. Geriye dönük uyumsuz değişiklikler yalnızca major sürümde yapılır.
- `Version` sabiti `1.0.0` oldu.

### Güvenlik

- Sınırsız JSON gövdesiyle bellek tüketimi engellendi; sınır hem `Content-Length` hem de gerçek okuma sırasında uygulanır.
- `BindJSON` ve `DecodeJSON` nil context/request/body durumunda panic yerine `ErrNilContext`, `ErrNilRequest` veya `ErrNilBody` döndürür.
- Denetim kapsamı ve üretim sorumlulukları (HTTPS, CSRF, rate limit, server timeout) README'de belgelendi.
