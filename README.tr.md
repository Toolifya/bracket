# Bracket

**Diller:** [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md)

[![CI](https://github.com/Toolifya/bracket/actions/workflows/ci.yml/badge.svg)](https://github.com/Toolifya/bracket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Toolifya/bracket.svg)](https://pkg.go.dev/github.com/Toolifya/bracket)
[![Go Report Card](https://goreportcard.com/badge/github.com/Toolifya/bracket)](https://goreportcard.com/report/github.com/Toolifya/bracket)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go)](https://go.dev/dl/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)

Go için **derleme zamanı odaklı**, **sıfır bağımlılıklı** web framework'ü. Yalnızca Go standart kütüphanesini kullanır.

> Sürüm notları: [CHANGELOG.md](CHANGELOG.md). Durum: `v1.4.0` — kararlı API. HTTP çekirdeği, derleme zamanı route/URL/container/config/doğrulama/form/migration/komut/görev/politika/görünüm/event üretimi, auth/session, `database/sql` builder'ları, cache/storage, queue/mail/event/scheduler, SSE/WebSocket, imzalı URL'ler, görsel işleme, metrik/tracing ve CLI çalışıyor. Sürümleme politikası için [Sürümleme ve API kararlılığı](#sürümleme-ve-api-kararlılığı) bölümüne bakın.

## İlkeler

- **Sıfır bağımlılık.** `go.mod` içinde `require` yoktur; çerçeve yalnızca stdlib üzerine kuruludur.
- **Derleme zamanı.** Rotalar `//bracket:route` yorumlarından `bracket generate` ile Go koduna dönüştürülür. Runtime reflection, runtime route taraması veya service locator yoktur.
- **Modüler ve parçalı.** Her paket tek bir konudan, her dosya tek bir işten sorumludur.
- **Go hissi.** Handler'lar sıradan Go fonksiyonlarıdır; derleyici ve IDE her bağlantıyı görür.

## Hızlı başlangıç

Go 1.24 veya üstü gerekir.

CLI'yi kurup yeni bir proje iskelesi oluşturmak için:

```bash
go install github.com/Toolifya/bracket/cmd/bracket@latest
bracket new
```

`bracket new` etkileşimli olarak proje adı, modül yolu ve şablon (`minimal`, `api` veya `web`) sorar. Doğrudan dizin vererek etkileşimsiz minimal proje de oluşturabilirsiniz:

```bash
bracket new ../demo
cd ../demo
go generate ./...
go run .
```

Depo içinden çalıştırmak için:

```bash
go run ./cmd/bracket new ../demo
cd ../demo
go generate ./...
go run .
```

Mevcut örnek uygulamayı denemek için:

```bash
# Örnek uygulamanın rotalarını, container'ını, doğrulamalarını, migration'larını, komutlarını, görevlerini, politikalarını, görünümlerini ve event'lerini üret
go generate ./examples/hello

# Çalıştır
go run ./examples/hello
```

```bash
curl http://localhost:8080/
curl http://localhost:8080/users/42
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada"}'

# Cache, storage, mail, queue ve event akışını tek istekte dener
curl -X POST http://localhost:8080/features \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada","email":"ada@example.com"}'
```

Sunucu adresi `BRACKET_ADDR` ile değiştirilebilir:

```bash
BRACKET_ADDR=127.0.0.1:9000 go run ./examples/hello
```

`bracket serve`, bir proje dizininde `go run .` çalıştırır; `-generate` ile önce kod üretir, `-addr` ile adresi `ADDR` ve `BRACKET_ADDR` olarak dışa aktarır:

```bash
go run ./cmd/bracket serve -generate -addr :8080 ../demo
```

## Rotalar

Bir paket içindeki yorumlar taranır:

```go
//bracket:route GET /users/{id} -> users.Show
//bracket:route POST /users -> users.Create requireJSON
```

```bash
go run ./cmd/bracket generate ./app
go run ./cmd/bracket generate -check ./app   # CI için: dosya bayatsa 1 döner
```

Üretilen dosya `routes_gen.go`:

```go
func RegisterRoutes(r *http.Router) {
	// GET /users/{id}
	r.Get("/users/{id}", users.Show)
	// POST /users
	r.Post("/users", users.Create, requireJSON)
}
```

Handler imzası:

```go
func (u *UserController) Show(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"id": c.Param("id")})
}
```

### Route sözdizimi

| Biçim | Anlam |
|---|---|
| `/users` | statik |
| `/users/{id}` | tek segment parametresi |
| `/files/{path...}` | kalan yolu yakalar; son segment olmalıdır |

- Statik segmentler parametrelerden, parametreler catch-all'dan önce denenir.
- Sondaki `/` yok sayılır (`/health` ve `/health/` aynıdır).
- `HEAD` isteği, açık bir `HEAD` rotası yoksa `GET` rotasına düşer.
- Yol var ama metot yoksa `405` ve `Allow` başlığı döner.

### URL üretimi

Rotaya `name=` verilerek derleme zamanında `urls_gen.go` üretilir:

```go
//bracket:route GET /users/{id} -> users.Show name=user.show
//bracket:route GET /files/{path...} -> Files name=file
```

```go
link := URLs{}.UserShow("42")   // /users/42
file := URLs{}.File("a/b.txt")  // /files/a/b.txt
```

- Adlar `[A-Za-z][A-Za-z0-9_.-]*` biçimindedir; metot adı PascalCase'e çevrilir (`user.show` → `UserShow`).
- Parametreler rota sırasına göre `string` alınır. Tek segmentler `url.PathEscape` ile, catch-all değerleri segment segment kaçışlanır.
- `http.PathFor(pattern, params...)` doğrudan da kullanılabilir; eksik/fazla parametre programlama hatası olarak panic eder.
- Üretilen URL yalnızca yolu içerir; query veya fragment eklemek uygulamaya aittir. `URLs` tip adı rezervedir.

### Container tabanlı handler'lar

`@Controller.Method` sözdizimi, handler'ı üretilen container'dan çözer:

```go
//bracket:inject
type TodoController struct {
	Store *TodoStore
}

//bracket:route GET /todos -> @TodoController.Index
func (c *TodoController) Index(ctx *http.Context) error {
	return ctx.JSON(http.StatusOK, c.Store.All())
}
```

`RegisterRoutes(router)` container'ı `NewContainer()` ile kendisi oluşturur. Uygulama zaten bir container oluşturduysa `RegisterRoutesWith(router, container)` kullanılır.

### Middleware

```go
kernel := http.NewKernel(router)
kernel.Use(middleware.Logger())
```

Güvenlik ve gözlemlenebilirlik için hazır middleware'ler:

```go
store := session.NewMemoryStore()
sessions := session.New(store, session.WithSecure(true))

limiter, err := middleware.NewRateLimiter(middleware.RateLimitConfig{
	Limit:  60,
	Window: time.Minute,
})
if err != nil {
	return err
}

cors, err := middleware.NewCORS(middleware.CORSConfig{
	AllowedOrigins:   []string{"https://app.example.com"},
	AllowedMethods:   []string{http.MethodGet, http.MethodPost},
	AllowedHeaders:   []string{"Content-Type", "X-CSRF-Token", "X-Request-ID"},
	AllowCredentials: true,
	MaxAge:           10 * time.Minute,
})
if err != nil {
	return err
}

clientIP, err := middleware.ClientIP(middleware.ClientIPConfig{
	TrustedProxies: []string{"10.0.0.0/8"},
})
if err != nil {
	return err
}

kernel.Use(
	middleware.Logger(),
	middleware.RequestID(),
	clientIP,
	middleware.BodyLimit(10 << 20),
	middleware.SecureHeaders(),
	cors.Middleware(),
	limiter.Middleware(),
	sessions.Middleware(),
	middleware.CSRF(),
)
```

- İlk eklenen middleware en dıştadır. `RequestID` dışta olmalıdır; `ClientIP`, `RateLimiter`'dan önce gelmelidir; `BodyLimit` gövde okuyan middleware'lerden önce gelmelidir; CORS preflight'ı oturum/CSRF'den önce yanıtlamalıdır; `CSRF`, oturum middleware'inden sonra çalışmalıdır.
- `RequestID`, geçerli gelen `X-Request-ID` değerini korur; yoksa 16 rastgele bayttan kimlik üretir. Değer `RequestIDFrom(c)` ile okunur ve `Logger` tarafından `request_id` alanına eklenir.
- `SecureHeaders` varsayılan olarak katı CSP, `nosniff`, `DENY`, `no-referrer` ve sınırlı `Permissions-Policy` yazar. HSTS varsayılan olarak kapalıdır; HTTPS'te `SecureHeadersWith` ile açın. Varsayılanları değiştirmek için `DefaultSecurityHeaders()` ile başlayın.
- `CSRF`, oturuma bağlı senkronizasyon token'ı üretir. Güvenli metotlarda token'ı hazırlar ve `CSRFToken(c)` ile şablona verir. `POST`/`PUT`/`PATCH`/`DELETE` istekleri token'ı `X-CSRF-Token` başlığında veya `_csrf` form alanında taşımalıdır. Başarısız doğrulama ayrıntı sızdırmadan `403` döner. JSON API gibi muaf yollar için `CSRFWith(CSRFConfig{Except: []string{"/api/*"}})` kullanın; `/*` ile biten girdiler önek eşleşmesidir. Giriş sonrası `RotateCSRFToken(c)` çağırın.
- `ClientIP`, ters proxy arkasında istemci adresini çözer. `X-Forwarded-For` (veya `Header` ile seçilen başlık) yalnızca doğrudan bağlantı `TrustedProxies` listesindeki bir proxy'den geldiyse okunur; zincir sağdan sola yürünerek ilk güvenilmeyen adres seçilir. Sonuç `ClientIPFrom(c)` ile okunur. Boş `TrustedProxies` forwarding başlıklarını tamamen yok sayar.
- `RateLimiter` süreç içi varsayılan store ile sabit pencereli bir sınırdır. Varsayılan anahtar `ClientIPKey`'dir; `ClientIP` middleware'i eklendiğinde çözülen istemci adresini otomatik kullanır, aksi halde `RemoteAddr`'e düşer. Çok örnekli dağıtımda `NewRateLimiterWithStore` ve `SQLRateLimitStore` ile paylaşılan bir sınır kurun. Sınır aşımı `429` ve `Retry-After` üretir; `MaxEntries` bellek store'unun kullanımını sınırlar.
- `Timeout(d)`, isteğe context deadline ekler. Handler ve DB/HTTP çağrıları context'i onurlandırmalıdır; `context.DeadlineExceeded` `504` döner. Handler zorla durdurulmaz.
- `BodyLimit(n)`, istek gövdesini `n` baytla sınırlar. `Content-Length` aşımı handler çalışmadan `413` ile reddedilir; chunked veya yanlış bildirilmiş uzunluktaki gövdeler okuma sırasında sınırlanır ve `http.ErrBodyTooLarge` döner. Pozitif olmayan `n` sınırı kapatır. `BindJSON`/`BindForm` kendi varsayılan sınırlarını korur; rota bazlı daha dar bir sınır için `DecodeJSONLimit` veya `BindFormLimit` kullanın. Gövde okuyan diğer middleware'lerden önce ekleyin.
- `SignedURL(secret)`, grubu `auth.SignURL` ile üretilmiş geçerli imzalı URL'lerle açar. Eksik, kurcalanmış veya süresi dolmuş imzalar ayrıntı sızdırmadan `403` döner; boş secret `500` üretir. Medya gruplarına uygulayın.
- `Compress`, `Accept-Encoding`'e göre codec müzakeresi yapar. Yerleşik `Gzip` ve `Deflate` codec'leri vardır; metin/JSON/JS/XML/SVG yanıtlarını sıkıştırır. İkili içerik, Range, `HEAD`, `204/304`, SSE ve zaten kodlanmış yanıtlar atlanır; `Vary: Accept-Encoding` eklenir.
- Brotli gibi ek codec'ler `middleware.Compressor` arayüzüyle uygulama tarafından bağlanır; framework hiçbir codec kütüphanesi import etmez:

```go
type brotliCodec struct{}

func (brotliCodec) Encoding() string { return "br" }
func (brotliCodec) NewWriter(w io.Writer) (middleware.CompressedWriter, error) {
	return brotli.NewWriter(w), nil // Flush + Close uygulayan adaptör
}

kernel.Use(middleware.CompressWith(middleware.CompressConfig{
	Compressors: []middleware.Compressor{
		brotliCodec{},
		middleware.Gzip(0),
		middleware.Deflate(0),
	},
}))
```
- `NewCORS`, en az bir kesin origin veya `AllowOriginFunc` ister; sessiz bir `*` varsayılanı yoktur. `"*"` tek başına kullanılabilir ve `AllowCredentials` ile birleştirilemez. Eşleşen origin yanıta yazılır; dinamik origin'lerde `Vary: Origin` korunur.
- CORS preflight isteğinde origin, istenen metot ve istenen başlıklar doğrulanır; başarılı yanıt `204`, `Access-Control-Allow-Methods` ve yapılandırılmışsa `Access-Control-Allow-Headers` taşır. Reddedilen preflight ayrıntı sızdırmadan `403` döner.
- Basit isteklerde izin verilmeyen origin engellenmez; yalnızca CORS başlıkları yazılmaz ve tarayıcı politikayı uygular. CORS bir kimlik doğrulama veya yetkilendirme katmanı değildir; uçları ayrıca koruyun.
- `AllowedHeaders` boşsa özel istek başlığı isteyen preflight reddedilir. Metot ve başlık listelerinde `"*"` kabul edilmez; değerler açıkça yazılmalıdır. `MaxAge` 24 saatle sınırlanır, sıfır başlığı atlar. `Vary` değerleri yinelenmeden eklenir.

Gruplar:

```go
api := router.Group("/api", authMiddleware)
api.Get("/me", users.Me)

v1 := api.Group("/v1")
v1.Post("/users", users.Create)
```

Annotation üzerinde middleware, handler'dan sonra yazılır; ilk yazılan middleware en dıştakidir:

```go
//bracket:route POST /users -> users.Create requireJSON
```

## Statik dosyalar

`Router.Static` bir dizini URL öneki altında sunar; `Router.StaticFS` aynı şeyi `embed.FS` gibi bir dosya sistemi için yapar:

```go
router.Static("/assets", "public")
router.StaticFS("/static", embeddedFiles)
```

- Disk servisi `os.Root` kullanır; `..` ve kök dışına çıkan sembolik bağlantılar `404` döner. Dizin listelemesi kapalıdır.
- Dizin istekleri `index.html` sunar (`/assets` ve `/assets/nested`).
- `ETag`, `Last-Modified`, `Range` ve `If-None-Match` desteklenir; koşullu istek `304`, `HEAD` gövdesiz döner.
- Geçersiz önek, boş veya okunamayan dizin `Static` çağrısında panic eder; bunlar programlama hatasıdır.
- `StaticFS` için `embed` kökünü `fs.Sub` ile alt dizine indirebilirsiniz.

## Yanıtlar ve çerezler

```go
func Export(c *http.Context) error {
	c.SetCookie(&http.Cookie{
		Name:     "theme",
		Value:    "dark",
		Path:     "/",
		HttpOnly: true,
	})
	return c.Download("report.csv", data)
}
```

- `Bytes` ham bayt, `Stream` bir `io.Reader`'ı kopyalar, `Download` dosyayı ek olarak sunar (`Content-Disposition`).
- `Cookie` istekten çerez okur; `SetCookie` ve `DeleteCookie` yanıt çerezlerini yönetir. Yanıt yazılmadan önce çağırın.
- `Download` dosya adındaki CR/LF, tırnak ve yol ayırıcılarını temizler; `filename*` RFC 5987 biçiminde kodlanır.
- `SendContent(name, modTime, io.ReadSeeker)` bir dosyayı Range, `HEAD`, `Last-Modified` ve koşullu isteklerle sunar; uygulama dosyayı kendisi açıp kapatır:

```go
file, err := os.Open(path)
if err != nil {
	return err
}
defer file.Close()
info, err := file.Stat()
if err != nil {
	return err
}
return c.SendContent(filepath.Base(path), info.ModTime(), file)
```

- `EventStream()` `text/event-stream` yanıtı başlatır; `Send`/`SendWithID` olayları, `Comment` keep-alive satırlarını, `Retry` yeniden bağlanma süresini yazar. `string`, `[]byte` ve `json.RawMessage` ham; diğer değerler JSON olarak kodlanır. Çok satırlı veriler `data:` satırlarına bölünür ve her olay flush edilir:

```go
func Progress(c *http.Context) error {
	stream, err := c.EventStream()
	if err != nil {
		return err
	}
	if err := stream.Retry(3 * time.Second); err != nil {
		return err
	}
	return stream.Send("progress", map[string]int{"percent": 50})
}
```

- `EventStream` eşzamanlı yazıma uygundur; uzun döngülerde `c.Request.Context().Done()` kanalını da izleyin. `Compress` SSE yanıtlarını sıkıştırmaz.
- Yeniden bağlanan istemci son olay kimliğini `Last-Event-ID` başlığıyla gönderir; `c.Request.Header.Get("Last-Event-ID")` ile okuyup kaldığınız yerden devam edebilirsiniz.

### Problem Details

`http.ProblemHandler` hataları RFC 9457 uyumlu `application/problem+json` olarak yazar:

```go
kernel.SetErrorHandler(http.ProblemHandler)

return http.NewProblem(http.StatusForbidden, "Forbidden", "no access").
	WithExtension("code", "media_locked")
```

- `Problem` alanları: `type`, `title`, `status`, `detail`, `instance`; `WithExtension` ek üyeler ekler.
- Doğrulama hataları `errors` alanında alan→mesaj haritası olarak yer alır.
- 5xx yanıtlarında iç hata ayrıntısı istemciye sızdırılmaz; `WithError` yalnızca hata zinciri/log içindir.
- Varsayılan `{"error": ...}` gövdesi değişmez; problem formatı isteğe bağlıdır.
- Sunucu tarafında render edilen uygulamalar için `http.HTMLErrorHandler` basit, kaçışlanmış bir HTML hata sayfası üretir; doğrulama hatalarını listeler.

### WebSocket

`github.com/Toolifya/bracket/websocket` RFC 6455 sunucu tarafını yalnızca standart kütüphaneyle uygular:

```go
func Echo(c *http.Context) error {
	conn, err := websocket.DefaultUpgrader.Upgrade(c.Writer, c.Request)
	if err != nil {
		return err
	}
	defer conn.Close()
	for {
		kind, data, err := conn.ReadMessage()
		if err != nil {
			return nil
		}
		if err := conn.WriteMessage(kind, data); err != nil {
			return nil
		}
	}
}
```

- `Upgrade` HTTP/1.1 el sıkışmasını doğrular, bağlantıyı devralır ve `101 Switching Protocols` yanıtını yazar. Geçersiz el sıkışmaları `400`, `403`, `405` veya `426` HTTP hatası döner.
- `ReadMessage` metin/binary mesajları, parçalı (fragmented) çerçeveleri, ping/pong ve close el sıkışmasını yönetir. `WriteMessage`/`WriteText`/`WriteBinary` tek çerçeve yazar; `WritePing`/`WritePong` kontrol çerçeveleridir.
- Varsayılan mesaj sınırı **1 MiB**'dir (`DefaultReadLimit`); `Upgrader.ReadLimit` ile değiştirin. `Subprotocols` istemcinin sunduğu alt protokollerden birini seçer; `CheckOrigin` varsayılan olarak `Origin` host'unu istek `Host`'u ile karşılaştırır.
- Okumalar tek goroutine'de yapılmalıdır; yazımlar eşzamanlı kullanıma uygundur. Bağlantı kapanınca `ReadMessage` `*CloseError` veya `ErrClosed` döner.
- Protokol yalnızca HTTP/1.1 üzerinde çalışır; HTTP/2 WebSocket (RFC 8441) `net/http` hijack desteği olmadığı için kapsam dışıdır. Uzun ömürlü bağlantılar için sunucunun `WriteTimeout` değerini kapatın veya yükseltin.
- `Compress` middleware'i hijack'i destekler; WebSocket yanıtları sıkıştırılmaz. Örnek uygulamada `GET /ws` echo endpoint'i vardır.

- `c.OnFinish(fn)`, yanıt tamamlandıktan sonra (panic recovery ve hata yönetimi dahil) çalışır; ters sırada çalışır. Sıkıştırma gibi saran writer'ları kapatmak için kullanılır.

## Sunucu ve graceful shutdown

`Kernel`, `net/http.Server`'ı güvenli varsayılan zaman aşımlarıyla kurar. Alanlar `ServerConfig` ile özelleştirilir; sıfır değer `Default*` sabitini kullanır, negatif değer ilgili zaman aşımını kapatır:

```go
server := kernel.ServerWith(http.ServerConfig{
	Addr:              ":8080",
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       30 * time.Second,
	WriteTimeout:      30 * time.Second, // SSE/WebSocket için negatif değer verin
	IdleTimeout:       60 * time.Second,
})
```

Varsayılanlar: `DefaultReadHeaderTimeout` 5 sn, `DefaultReadTimeout` 60 sn, `DefaultWriteTimeout` 60 sn, `DefaultIdleTimeout` 60 sn. Büyük dosya yüklemesi veya uzun ömürlü akış kullanan uygulamalar ilgili alanı açıkça ayarlamalıdır.

`Kernel.Run`, context iptalinde yeni bağlantıları durdurur ve uçuştaki istekleri en fazla kapatma zaman aşımı boyunca bekler. Sinyalleri uygulama bağlar:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

kernel.SetShutdownTimeout(10 * time.Second) // varsayılan 5 sn
if err := kernel.Run(ctx, ":8080"); err != nil {
	return err
}
```

Temiz kapanışta `Run` `nil` döner; dinleme veya kapatma hatası aynen döner. Graceful shutdown gerekmiyorsa `Server` ve `ListenAndServe` geriye dönük uyumlu şekilde kullanılabilir.

## Metrikler

`github.com/Toolifya/bracket/metrics`, HTTP isteklerini Prometheus metin formatında toplar. Registry'yi middleware ve `/metrics` ucu arasında paylaşın:

```go
registry := metrics.New()
kernel.Use(registry.Middleware())

router.Get("/metrics", registry.Handler())
```

- `http_requests_total{method,route,status}` sayacı, `http_request_duration_seconds` histogramı ve `http_active_requests` gauge'ı üretilir.
- `route` etiketi eşleşen desendir (`/users/{id}`); ham yol kullanılmaz, böylece seri kardinalitesi sınırlı kalır. Eşleşmeyen istekler `unmatched` olur.
- `DefaultBuckets` histogram sınırlarını verir; registry oluşturulurken kopyalanır.
- Handler `text/plain; version=0.0.4` ve `Cache-Control: no-store` yazar; çıktı deterministik sıralıdır.
- `/metrics` ucu bir yetkilendirme katmanı değildir; üretimde özel ağa veya korumalı bir rotaya alınmalıdır.

## Tracing

`github.com/Toolifya/bracket/tracing`, W3C `traceparent` başlığını ayrıştırır ve span'ı `context.Context` üzerinde taşır:

```go
kernel.Use(tracing.Middleware())

func Handler(c *http.Context) error {
	span, ok := tracing.FromContext(c.Request.Context())
	if ok {
		log.Printf("trace=%s span=%s", span.TraceID, span.SpanID)
	}
	return c.String(http.StatusOK, "ok")
}
```

- Gelen geçerli `traceparent` aynı izde yeni bir span başlatır; yoksa yeni iz üretilir. Örnekleme kararı korunur.
- `X-Trace-ID` yanıt başlığı varsayılan olarak yazılır; `MiddlewareWith(Config{ResponseHeader: &empty})` ile kapatılır.
- Düşük seviyeli yardımcılar: `New`, `NewSpan`, `Parse`, `SpanContext.Header`, `WithContext`, `FromContext`.
- Geçersiz, sıfır kimlikli veya desteklenmeyen sürümlü başlıklar reddedilir.

## Container ve Config

`v0.2` ile bağımlılıklar derleme zamanında çözülür. Runtime reflection, service locator veya container lookup yoktur; üretilen kod sıradan Go kodudur.

```go
//bracket:provide
func NewUserRepository(logger *slog.Logger) *UserRepository

//bracket:provide
func NewUserService(repo *UserRepository, cfg *Config) (*UserService, error)

//bracket:inject
type App struct {
	Service *UserService
	Config  *Config
	Logger  *slog.Logger
}

//bracket:config
type Config struct {
	Addr    string        `env:"ADDR" default:":8080"`
	Debug   bool          `env:"DEBUG" default:"false"`
	Timeout time.Duration `env:"TIMEOUT" required:"true"`
}
```

`bracket generate` bağımlılık grafiğini topolojik sıraya koyar ve `container_gen.go` üretir:

```go
func NewContainer() (*Container, error) {
	container := &Container{}
	var err error
	container.Logger = slog.Default()
	container.Config, err = bracketLoadConfig()
	// ...
	container.UserService, err = NewUserService(container.UserRepository, container.Config)
	// ...
	return container, nil
}
```

Kurallar:

- Constructor `T` veya `(T, error)` döndürür; variadic ve generic olamaz.
- Her tip için tek sağlayıcı vardır; lifetime başlangıçta singleton'dır.
- Eksik sağlayıcı, yinelenen sağlayıcı ve döngü `bracket generate` sırasında kaynak konumuyla bildirilir.
- `*slog.Logger` yerleşiktir; istenirse kullanıcı kendi sağlayıcısıyla değiştirebilir.
- `//bracket:inject` alanları normal Go struct literal'i ile doldurulur; `inject:"-"` alanı atlar.
- Config tipleri `string`, `bool`, `int`, `int64`, `uint64`, `float64` ve `time.Duration` destekler.
- `env`, `default`, `required:"true"` etiketleri kullanılır; `env:"-"` alanı yok sayar.
- Zorunlu bir değişken boşsa `NewContainer` hata döner.
- Annotation'lar kaldırıldığında eski `container_gen.go` bir sonraki üretimde silinir.

Örnek uygulama bu mekanizmayı kullanır:

```bash
BRACKET_ENV=production BRACKET_ADDR=127.0.0.1:9000 go run ./examples/hello
```

## Doğrulama ve Binding

Request struct'ları `validate` etiketleriyle işaretlenir:

```go
type CreateUser struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}
```

`bracket generate`, `validate_gen.go` içinde `func (value *CreateUser) Validate() error` üretir. Runtime'da etiket ayrıştırma veya reflection yoktur; kurallar ve mesajlar derleme zamanında sabitlenir.

- Hata anahtarı önce `json`, sonra `form` etiketi, ikisi de yoksa Go alan adıdır.
- `required` olmayan alanlarda diğer kurallar yalnızca alan sıfır/boş değilse çalışır. Zorunlu bir sayısal veya metin alanında `min`/`max` uygulanmasını istiyorsanız `required` ekleyin.

```go
func (u *UserController) Create(c *http.Context) error {
	var input CreateUser
	if err := c.BindJSON(&input); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, input)
}
```

`BindJSON` önce katı JSON çözümü yapar, sonra `Validate` çağırır. Geçersiz JSON `400`, doğrulama hatası `422` olur. Gövde varsayılan olarak 10 MiB ile sınırlıdır; aşım `413` döner. İstek başına daha dar bir sınır için `DecodeJSONLimit` kullanılabilir. Varsayılan gövde:

```json
{
  "error": {
    "status": 422,
    "message": "validation failed",
    "fields": {
      "name": "must be at least 2 characters"
    }
  }
}
```

| Kural | Desteklenen alanlar | Anlam |
|---|---|---|
| `required` | string, bool, sayı, pointer, slice, map | boş/sıfır olamaz; bool için `true` olmalı |
| `min=N` / `max=N` | string, sayı, slice, map, nested slice | en az/en çok N karakter/sayı/öğe |
| `len=N` | string, slice, map, nested slice | tam N karakter/öğe |
| `email` | string | geçerli e-posta adresi |
| `url` | string | scheme ve host içeren mutlak URL |
| `uuid` | string | kanonik 8-4-4-4-12 UUID |
| `gt=N` / `gte=N` / `lt=N` / `lte=N` | sayı | N ile karşılaştırma |
| `eqfield=Alan` / `nefield=Alan` | string, bool, sayı | başka bir alanla eşit/farklı |
| `nested` | nested struct, pointer, slice | alt `Validate()` metodunu çağırır |

- Alan yolu `json` etiketi varsa ondan, yoksa Go alan adından gelir.
- Zorunlu olmayan alanlar boşsa diğer kurallar atlanır.
- `validate:"-"` alanı tamamen yok sayar; etiketsiz alanlar doğrulanmaz.
- `eqfield`/`nefield` yalnızca aynı ailedeki alanları (string, bool veya sayı) karşılaştırabilir.
- `nested` dört biçimi destekler: değer, pointer (nil ise atlanır), slice ve slice-of-pointer (nil öğeler atlanır).
- İç içe hatalar alan yoluyla birleştirilir: `address.city`, `items[0].name`.
- Generic tipler ve elle yazılmış `Validate` metodu hâlâ üretim hatasıdır.

### İç içe doğrulama

`nested` kuralı, alt tipin üretilmiş veya elle yazılmış `Validate() error` metodunu çağırır. Alt tipin kendisi de `validate` etiketleri taşıyabilir:

```go
type Address struct {
	City string `json:"city" validate:"required,min=2"`
	Zip  string `json:"zip" validate:"required,len=5"`
}

type CreateUser struct {
	Name     string     `json:"name" validate:"required"`
	Address  Address    `json:"address" validate:"nested"`   // değer
	Billing  *Address   `json:"billing" validate:"nested"`   // pointer, nil ise atlanır
	Previous []Address  `json:"previous" validate:"nested"`  // slice
	Friends  []*Address `json:"friends" validate:"nested"`   // slice-of-pointer
}
```

Slice alanlarında `min`/`max`/`len` uzunluk kuralı ile `nested` öğe doğrulaması birlikte kullanılabilir:

```go
type Cart struct {
	Items []Item `json:"items" validate:"min=1,max=3,nested"`
}
```

Hatalar `validation.Errors` sırasını korur; örneğin boş bir adres `address.city` ve `address.zip` alanlarını üretir.

### Form binding

`application/x-www-form-urlencoded` ve `multipart/form-data` gövdeleri ile query parametreleri, `form` etiketli alanlara derleme zamanında üretilen `BindForm` metoduyla bağlanır:

```go
type CreateUser struct {
	Name     string   `json:"name" form:"name" validate:"required,min=2"`
	Email    string   `json:"email" form:"email" validate:"required,email"`
	Tags     []string `form:"tags"`
	Remember *bool    `form:"remember"`
}

func (u *UserController) CreateForm(c *http.Context) error {
	var input CreateUser
	if err := c.BindForm(&input); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, input)
}
```

`bracket generate`, en az bir `form` etiketi taşıyan her tip için `bind_gen.go` içinde `func (value *Type) BindForm(form url.Values) error` üretir. Etiketsiz alanlar yok sayılır, `form:"-"` alanı tamamen dışlanır ve etiketin virgülden sonraki seçenekleri yok sayılır.

- Gövde değerleri query değerlerinden önce gelir; aynı anahtar için gövde kazanır ve query değerleri sonuna eklenir.
- `string`, `bool`, işaretli/işaretsiz tam sayılar, `float32`/`float64`, bu tiplerin yerel adlandırılmış karşılıkları, bunların pointer ve slice türleri desteklenir. Struct, map, interface, array ve iç içe pointer/slice üretim hatasıdır.
- Boş veya eksik sayı/bool değeri alanı sıfırlar ve hata üretmez; pointer nil olur. Sayı/bool slice türlerinde boş öğeler atlanır; string slice türleri boş string değerini korur.
- `bool` için büyük/küçük harf duyarsız `1`, `true`, `on`, `yes`, `0`, `false`, `off`, `no` kabul edilir. `float` değerlerinde `NaN` ve `Inf` reddedilir.
- Gövde varsa `application/x-www-form-urlencoded` veya `multipart/form-data` kabul edilir; diğer içerik türleri `415`, bozuk query/gövde `400`, limit aşımı `413`, doğrulama hatası `422` olur.
- Varsayılan gövde sınırı 10 MiB değerindedir; `BindFormLimit` ile istek başına daraltılır. Content-Length değerine güvenilmez, sınır okuma sırasında da uygulanır.
- Başarılı bağlamadan sonra `Validate` varsa çalıştırılır. `BindForm`, CSRF/session middleware gövdeyi önceden ayrıştırmışsa `Request.PostForm` değerlerini yeniden kullanır.
- Form binding bir kimlik doğrulama veya yetkilendirme katmanı değildir; uçlar ayrıca `auth`, `session` veya policy middleware ile korunmalıdır.

### Query binding

Aynı `form` etiketleri query string için de kullanılır:

```go
type SearchQuery struct {
	Q    string `json:"q" form:"q" validate:"required,min=2"`
	Page int    `json:"page" form:"page" validate:"min=1"`
}

func Search(c *http.Context) error {
	var input SearchQuery
	if err := c.BindQuery(&input); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, input)
}
```

`BindQuery`, gövdeyi okumadan yalnızca URL query değerlerini bağlar ve `Validate` çalıştırır. Üretilen `BindForm` metodu yeniden kullanılır.

### Dosya yükleme

`multipart/form-data` gövdesi `BindForm` ile metin alanlarını bağlar; yüklenen dosyalar `FormFile` ve `FormFiles` ile okunur:

```go
func Upload(c *http.Context) error {
	file, err := c.FormFile("avatar")
	if err != nil {
		return err
	}
	if file.Size > 2<<20 {
		return http.BadRequest("avatar is too large")
	}
	kind, err := file.DetectContentType()
	if err != nil {
		return err
	}
	if kind != "image/png" {
		return http.BadRequest("avatar must be a PNG")
	}

	dir, err := os.MkdirTemp("", "uploads-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	path, err := file.Save(dir)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]string{"path": path})
}
```

Daha büyük dosyalar için `FormFileStream`, gövdeyi forma çözümlemeden doğrudan bir `io.Writer`'a akıtır; sınır aşımında `ErrBodyTooLarge` döner:

```go
func UploadStream(c *http.Context) error {
	f, err := os.CreateTemp("", "upload-*")
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := c.FormFileStream("avatar", 50<<20, f)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]any{
		"name": info.Filename,
		"type": info.ContentType,
		"size": info.Size,
	})
}
```

- `http.File` alanları: `Name` (form alanı), `Filename` (istemci adı; dizin ve kontrol karakterlerinden arındırılmış), `ContentType` ve `Size`.
- `Open` akış olarak okur, `Bytes(limit)` belleğe alır (`DefaultMaxFileBytes` 10 MiB), `Save(dir)` arındırılmış adla yazar ve **mevcut dosyanın üzerine yazmaz**; benzersiz bir ad gerekiyorsa `Open` ile kendi depolama stratejinizi kullanın.
- `DetectContentType`, bildirilen tür genel ise ilk 512 baytı koklar ve `text/html` sonucunu asla döndürmez.
- Multipart gövde de aynı 10 MiB sınırına tabidir; aşım `413`, eksik dosya `400` (`ErrFileNotFound`), bozuk multipart `400`, desteklenmeyen içerik türü `415` olur.
- `FormFile`/`FormFiles`, multipart olmayan isteklerde hata yerine dosya yokmuş gibi davranır. `MultipartForm` ve `ParseMultipartForm` ayrıştırılmış formu istek üzerinde önbelleğe alır.
- `FormFileStream(field, maxBytes, dst)`, gövdeyi forma çözümlemeden `dst` yazıcısına akıtır ve `FileStream` (`Field`, `Filename`, `ContentType`, `Size`) döner. `maxBytes` aşımı `ErrBodyTooLarge` (413), eksik alan `ErrFileNotFound` (400), desteklenmeyen içerik türü `415` olur. Aynı istekte `FormFile`/`FormFiles` ile karıştırılmamalıdır.
- `FormFilesStream(field, maxBytes, create)`, aynı alandaki her dosyayı `create(FileStream)` ile seçilen bir `io.Writer`'a akıtır ve `[]FileStream` döner. Alan yoksa veya istek multipart değilse boş liste döner; `maxBytes` her dosyaya ayrı uygulanır. Yazıcı `io.Closer` ise işlem sonunda kapatılır; hata durumunda o ana kadar akıtılan dosyalar döner.
- Dosya türü, boyutu ve içeriği uygulama tarafından ayrıca doğrulanmalıdır. `Save` yalnızca yol kaçışını engeller; kötü amaçlı dosya içeriğini temizlemez.

## Veritabanı ve Migration

Veritabanı katmanı `database/sql` üzerine incedir; sürücü uygulama tarafından import edilir ve çerçeve hiçbir sürücüyü kendisi import etmez:

```go
db, err := database.Open("sqlite", "file:app.db", database.Question{})
if err != nil {
	return err
}
defer db.Close()
```

`Question` SQLite/MySQL, `Dollar` PostgreSQL içindir. `DB` ve `Tx`, `database.Executor` arayüzünü karşılar; repository sözleşmeleri `context.Context` ve `database.Executor` alarak aynı kodun transaction içinde de çalışmasını sağlar. `DB.Transaction`, fonksiyon hata döndürürse veya panic olursa rollback, başarıda commit eder.

Sorgular saf builder'larla kurulur; değerler her zaman placeholder argümanıdır:

```go
query, args, err := database.Select("id", "name").
	From("users").
	WhereEq("id", 42).
	Build()
```

JOIN, gruplama ve HAVING de yapılandırılmış builder'larla kurulur; tablo/sütun adları doğrulanır:

```go
query, args, err := database.SelectRaw("users.id", "COUNT(posts.id)").
	From("users").
	LeftJoin("posts", "posts.user_id", "users.id").
	GroupBy("users.id").
	Having("COUNT(posts.id) > ?", 3).
	OrderByDesc("users.id").
	Limit(20).
	Build()
```

`SelectRaw`/`RawColumns`, `COUNT(...)` gibi sabit ifadeler için doğrulamasız kaçış kapısıdır; değerler yine parametre olarak bağlanır. Yalnızca güvenilir sabit SQL ile kullanın.

Filtre yardımcıları: `WhereNe`, `WhereGt`/`WhereGte`/`WhereLt`/`WhereLte`, `WhereNotIn`, `WhereBetween`/`WhereNotBetween`, `WhereLike`/`WhereNotLike` ve `WhereContains`. `WhereContains` LIKE jokerlerini kaçırır; kullanıcı araması `%`/`_` ile genişleyemez.

Dialect'ler: `Question` SQLite, `Dollar` PostgreSQL, `Backtick` MySQL ve `Bracket` SQL Server içindir; `Quote` tanımlayıcıları dialect'e göre kaçırır. Builder'lar `DISTINCT`, CTE (`With`), `UNION`/`UNION ALL`, `RIGHT`/`FULL JOIN`, `FOR UPDATE`/`FOR SHARE` ve çoklu satır INSERT destekler. Upsert için `OnConflict(...).DoUpdate(...)`/`DoNothing()` (PostgreSQL/SQLite) veya `OnDuplicateKey(...)` (MySQL); `Returning(...)` PostgreSQL/SQLite'ta eklenen/güncellenen satırları döner. `database.Expr`, güvenilir sabit ham SQL ifadeleri içindir:

```go
database.InsertInto("users").Columns("id", "name").Values(1, "Ada").
	OnConflict("id").DoUpdate("name", database.Expr("excluded.name"))
```

`Get` ve `All`, satırları struct'lara (`db`, sonra `json` etiketi, sonra alan adı; büyük/küçük harf duyarsız) veya skalerlere tarar; bilinmeyen kolonlar atlanır, NULL için pointer alanlar `nil` kalır:

```go
var users []User
err := database.All(ctx, db, &users, "SELECT id, name FROM users WHERE active = ?", true)
```

Session, cache ve rate limiter SQL store'ları `NewSQLStoreWith(exec)` / `NewSQLRateLimitStoreWith(exec)` ile transaction içinde de çalışır. `Purge` süresi dolmuş kayıtları siler; cache `Len`, rate limiter `Reset` sunar.

Sayfalama için `database.NewPage` ve `SelectBuilder.Paginate` kullanılır; boyut varsayılan 20, üst sınır 100'dür:

```go
page := database.NewPage(number, 20)
query, args, err := database.Select("id", "title").
	From("anime").
	Paginate(page).
	Build()
```

`Select`, `Insert`/`InsertInto`, `Update` ve `Delete`/`DeleteFrom` aynı `Builder` arayüzünü uygular. `Update` ve `DeleteFrom` en az bir koşul ister; tüm satırlar için açıkça `.All()` çağrılır. Boş tablo/kolon, boş koşul, argüman sayısı uyuşmazlığı ve negatif limit `Build` hatasıdır.

Migration'lar Go fonksiyonlarıdır ve yalnızca fonksiyonun doc yorumunda işaretlenir:

```go
//bracket:migration 20241203000000_create_users
func CreateUsers(ctx context.Context, tx *database.Tx) error {
	_, err := tx.Exec(ctx, "CREATE TABLE users (id INTEGER PRIMARY KEY)")
	return err
}
```

`bracket generate` migration'ları ada göre sıralayıp `migrations_gen.go` içindeki `Migrations` değişkenine kaydeder; bu ad rezervedir. `database.NewMigrator(db).Up(ctx, Migrations)` yalnızca bekleyenleri uygular ve uygulanan adları döndürür. İkinci çağrı boş liste döner. Uygulanan sürümler `schema_migrations(version, applied_at)` tablosunda tutulur; her migration kendi transaction'ında çalışır ve hata/panic kaydı da geri alır. Bekleyen bir migration, uygulanmış en yüksek sürümden küçükse runner hata döner.

### Ortamdan migration

`database.MigrateFromEnv` bağlantıyı ortam değişkenlerinden açar, bekleyenleri uygular ve havuzu kapatır:

```bash
DATABASE_DRIVER=sqlite \
DATABASE_DSN=file:app.db \
DATABASE_DIALECT=question \
go run ./cmd/migrate
```

- `DATABASE_DRIVER` varsayılan `sqlite`, `DATABASE_DSN` zorunludur.
- `DATABASE_DIALECT` `question`/`sqlite`/`mysql` veya `dollar`/`postgres`/`postgresql` olabilir.
- Sürücüyü uygulama import etmelidir; kayıtlı değilse `database.Open` açıklayıcı hata döner.
- `bracket new` iskelesi bu komutu `cmd/migrate` olarak üretir.

```bash
go run ./cmd/bracket generate ./app
go run ./cmd/bracket generate -check ./app # rotalar, container, doğrulama, migration, komut, görev, politika, görünüm ve event dosyaları
```


## Console ve Scheduler

Komutlar yalnızca fonksiyonun doc yorumunda işaretlenir. Düz komutlar `commands_gen.go` içindeki `Commands` listesine yazılır:

```go
//bracket:command greet
func Greet(ctx context.Context, args []string) error {
	fmt.Println("merhaba", strings.Join(args, " "))
	return nil
}
```

Bir komut container'dan bir değere ihtiyaç duyuyorsa `@Controller.Method` yazılır. `bracket generate`, metodu `//bracket:provide` veya `//bracket:inject` ile kayıtlı tipe bağlar ve `Commands` yerine `CommandsWith(container)` üretir:

```go
//bracket:inject
type App struct {
	Store *TodoStore
}

//bracket:command seed -> @App.Seed
func (a *App) Seed(ctx context.Context, args []string) error {
	return a.Store.Seed(ctx)
}
```

```go
container, err := NewContainer()
if err != nil {
	return err
}
if err := console.Run(ctx, CommandsWith(container), os.Args[1:]); err != nil {
	return err
}
```

Pakette en az bir container komutu varsa düz `Commands` değişkeni üretilmez; böylece container komutları sessizce atlanamaz.

`console.Run` ilk argümanı komut adı olarak çözer, kalanları handler'a geçirir. Bilinmeyen komut `console.UnknownCommandError`, argüman yoksa `console.ErrNoCommand` döner. Örnek uygulamada:

```bash
go run ./examples/hello version
go run ./examples/hello greet Ada
```

Zamanlanmış görevler beş alanlı cron ifadesiyle işaretlenir:

```go
//bracket:schedule cleanup 0 3 * * *
func Cleanup(ctx context.Context) error {
	return store.Purge(ctx)
}
```

Container'dan bir servise ihtiyaç duyan görevler `@Controller.Method` ile yazılır:

```go
//bracket:inject
type App struct {
	Store *TodoStore
}

//bracket:schedule cleanup 0 3 * * * -> @App.Cleanup
func (a *App) Cleanup(ctx context.Context) error {
	return a.Store.Purge(ctx)
}
```

`bracket generate`, `schedules_gen.go` içinde `Schedules` listesini üretir; en az bir container görevi varsa bunun yerine `SchedulesWith(container)` üretir. `scheduler.New(Schedules...)` görevleri doğrular; `Run(ctx)` dakika sınırlarında çalıştırır. `*`, liste, aralık ve `/adım` desteklenir; ayın günü ile haftanın günü birlikte kısıtlıysa OR uygulanır. Framework scheduler'ı kendiliğinden başlatmaz; uygulama `Run` çağrısını kendi yaşam döngüsüne bağlar.

## Auth ve Session

Parola hashleme stdlib PBKDF2-HMAC-SHA256 ile yapılır. Kodlanmış hash kendi parametrelerini taşır; her hash rastgele tuzlanır ve doğrulama sabit zamanlıdır:

```go
hash, err := auth.Hash("parola")
if err != nil {
	return err
}
ok, err := auth.Verify("parola", hash)
```

Özel iterasyon, anahtar veya tuz uzunluğu için `auth.Hasher` kullanılır. Bozuk hash `auth.ErrInvalidHash`, geçersiz yapılandırma `auth.ErrInvalidHashParams` döner.

### İmzalı token'lar

Süreli, HMAC-SHA256 imzalı token'lar parola sıfırlama, e-posta doğrulama ve imzalı medya URL'leri için kullanılabilir:

```go
token, err := auth.SignToken(map[string]any{"sub": "42", "purpose": "reset"}, secret, 15*time.Minute)
if err != nil {
	return err
}

claims, err := auth.VerifyToken(token, secret)
if errors.Is(err, auth.ErrExpiredToken) {
	// süresi dolmuş
}
```

- `exp` ve `iat` rezerve claim'lerdir; `SignToken` tarafından yazılır. `ttl <= 0` süresiz token üretir.
- İmza sabit zamanlı karşılaştırılır; boş secret reddedilir. Secret en az 32 rastgele bayt olmalı ve uygulama sırrı olarak saklanmalıdır.
- `VerifyTokenAt` deterministik doğrulama içindir.

### İmzalı medya URL'leri

`auth.SignURL` bir yolu süreli HMAC imzasıyla imzalar; `middleware.SignedURL` bir grubu yalnızca geçerli imzalı URL'lerle açar:

```go
signed, err := auth.SignURL("/media/ep1.mp4?quality=720", secret, 15*time.Minute)
if err != nil {
	return err
}

media := router.Group("/media", middleware.SignedURL(secret))
media.Get("/{path...}", serveEpisode)
```

- `SignURL`, yola `exp` ve `sig` query parametrelerini ekler; mevcut query parametreleri korunur ve imzaya dahil edilir. `ttl <= 0` süresiz URL üretir.
- İmza kaçışlanmış yol ile kanonik query string üzerindedir; `sig` dışındaki tüm parametreler korunur. Fragment sunucuya gitmediği için imzaya girmez.
- Doğrulama `VerifyURL`/`VerifyURLAt` ile yapılır. Boş secret `ErrEmptyURLSecret`, bozuk yapı `ErrMalformedURL`, yanlış imza `ErrInvalidURLSignature`, süre aşımı `ErrExpiredURL` döner.
- `SignedURL` eksik, kurcalanmış veya süresi dolmuş imzalarda ayrıntı sızdırmadan `403` döner. `SignedURLWith(SignedURLConfig{Now: ...})` deterministik test için saati değiştirir. Boş secret `500` üretir.
- `exp` ve `sig` parametre adları rezervedir; uygulama query parametreleri bu adları kullanmamalıdır.

Politikalar fonksiyonun doc yorumunda işaretlenir:

```go
//bracket:policy admin
func AdminPolicy(ctx context.Context, user *auth.User) error {
	if user == nil || user.ID == "" {
		return auth.ErrUnauthenticated
	}
	if !user.HasRole("admin") {
		return auth.ErrForbidden
	}
	return nil
}
```

Politika da container'dan çözülebilir:

```go
//bracket:policy admin -> @App.AdminPolicy
func (a *App) AdminPolicy(ctx context.Context, user *auth.User) error {
	return a.Store.RequireAdmin(ctx, user)
}
```

`bracket generate`, tam olarak `func(context.Context, *auth.User) error` imzasını doğrular. Tüm politikalar düzse `policies_gen.go` içinde `Policies` ile `CheckPolicy`; en az bir container politikası varsa `PoliciesWith(container)` ile `CheckPolicyWith(ctx, container, user, name)` üretir. Bilinmeyen politika `*auth.UnknownPolicyError` döner. Bu adlar rezervedir.

Session store'ları `Load/Save/Delete` sözleşmesini uygular. `MemoryStore` geliştirme ve test içindir; `SQLStore` `database/sql` üzerinde sabit `sessions` tablosunu kullanır:

```go
store := session.NewSQLStore(db)
if err := store.Ensure(ctx); err != nil {
	return err
}
manager := session.New(store,
	session.WithCookieName("bracket_session"),
	session.WithTTL(2*time.Hour),
	session.WithSecure(true),
	session.WithSameSite(stdhttp.SameSiteLaxMode),
)
kernel.Use(manager.Middleware())
```

Handler içinde:

```go
s := session.From(c)
s.Set("user_id", "42")
if err := s.Save(c.Request.Context(), c.Writer); err != nil {
	return err
}
```

### Flash mesajları

`Flash`, bir değeri yalnızca bir sonraki isteğe taşır. Form doğrulama sonrası kısa mesajlar için idealdir:

```go
session.From(c).Flash("status", "kaydedildi")
```

Sonraki istekte tüketin:

```go
if value, ok := session.From(c).GetFlash("status"); ok {
	// value
}
```

`Flashes()` tüm bekleyen değerleri kopyalayıp temizler. Tüketilmeyen flash'lar bir sonraki istekte düşer; değerler JSON uyumlu olmalıdır.

Varsayılanlar: 2 saat TTL, `bracket_session` adı, `/` yolu, `HttpOnly` ve `SameSite=Lax`. Kimlik 32 rastgele baytın raw URL-safe base64 kodudur. Bilinmeyen veya geçersiz çerez yeni oturum üretir; istemcinin seçtiği kimlik benimsenmez. Oturum sabitlemesini önlemek için kimlik doğrulamasından sonra `Regenerate` çağrılmalıdır. `Regenerate` ve `Destroy` yanıt yazılmadan önce çağrılmalıdır; çerez başlıkları gövdeden sonra değiştirilemez.

Veri JSON uyumlu olmalıdır. Bellek store'u veriyi JSON ile kopyalar; sayılar yüklemede `float64` olur. `MemoryStore` kalıcı değildir; üretimde `SQLStore` kullanılmalıdır.

## Görünümler

Görünüm katmanı `html/template` üzerine kuruludur. Şablonlar `embed` ile uygulama binary'sine gömülür; çalışma zamanında disk taranmaz ve her istekte yeniden ayrıştırılmaz.

Sabit dizin sözleşmesi:

```
views/
  layout.html
  home.html
  users/show.html
  partials/
    footer.html
```

Sayfalar yorumla kaydedilir:

```go
//bracket:view home
//bracket:view users/show
```

`bracket generate`, `views/NAME.html` dosyalarını bulur ve `views_gen.go` içinde şu sözleşmeyi üretir:

```go
func NewViews() (*view.Engine, error)
func NewViewsWith(options ...view.Option) (*view.Engine, error)
```

`NewViews`, layout ve bütün partial'larla birlikte sayfaları bir kez derler. Layout `"layout"` adıyla yüklenir ve sayfa gövdesini şu şekilde basar:

```html
<main>{{template "content" .}}</main>
{{template "partials/footer" .}}
```

Handler:

```go
func Home(c *http.Context) error {
	engine, err := NewViews()
	if err != nil {
		return err
	}
	return engine.Render(c, http.StatusOK, "home", map[string]string{
		"Title":   "Ana sayfa",
		"Message": "merhaba",
	})
}
```

Kurallar:

- `views/layout.html` zorunludur; `views/partials/` altındaki her `.html` dosyası özyinelemeli olarak keşfedilir. Partial adı `views/` sonrası yoldur (`partials/footer`).
- Sayfa dosyası düz gövdedir; `{{define "content"}}` yazılmaz. Sayfa, layout ve partial'larla birlikte `NewViews` içinde derlenir.
- `NAME` harf, rakam, `_`, `.`, `-`, `:` ve iç `/` içerebilir. `..`, boş segment, `partials/` öneki, `.html` soneki ve `layout` ile `content` rezerve adları reddedilir.
- `html/template` otomatik kaçışı açıktır. `template.HTML` gibi güven sınırını aşan türler framework tarafından sağlanmaz.
- `Engine.Render` önce tampona yazar; şablon hatasında yanıt durumu ve gövdesi değişmez. Başarıda `text/html; charset=utf-8` yazılır.
- Bilinmeyen sayfa `*view.UnknownViewError`, eksik/bozuk şablon `*view.TemplateError`, yürütme hatası `*view.RenderError` döndürür.
- `NewViewsWith(view.WithFuncs(...))` özel şablon fonksiyonları ekler; `NewViews()` bunu opciyonsuz çağırır:

```go
engine, err := NewViewsWith(view.WithFuncs(template.FuncMap{
	"upper": strings.ToUpper,
}))
```

- `views_gen.go` ve `//go:embed all:views` üretilir; `views` dizini binary'ye gömülür. `NewViews`, `NewViewsWith` ve `bracketViewFiles` adları rezervedir.

## Cache

`cache.Store` tek bir bayt sözleşmesi sunar: `Get`, `Set`, `Delete` ve `Clear`. `ttl <= 0` değerler süresiz yaşar. Anahtar boş olamaz ve en fazla 255 bayttır.

```go
store := cache.NewMemoryStore()
if err := cache.SetJSON(ctx, store, "user:42", profile, 15*time.Minute); err != nil {
	return err
}
profile, ok, err := cache.GetJSON[Profile](ctx, store, "user:42")
```

- `MemoryStore` değerleri kopyalayarak saklar; okuma ve yazma eşzamanlıdır. Geliştirme ve test içindir.
- `SQLStore` sabit `cache(key, value, expires_at)` tablosunu kullanır. `Ensure(ctx)` tabloyu oluşturur. Değerler `TEXT` sütununda base64 olarak tutulur; sürücüden bağımsızdır.
- Boş anahtar `ErrEmptyKey`, uzun anahtar `ErrKeyTooLong`, nil store `ErrNilStore` döner.
- `GetJSON` ve `SetJSON` yalnızca `encoding/json` kullanır; reflection tabanlı serializer yoktur.

Eşzamanlı ıskalamalarda tek yükleme için `cache.Loader` ve `GetOrLoad` kullanılır:

```go
loader := cache.NewLoader(store)
profile, err := cache.GetOrLoad(ctx, loader, "user:42", 15*time.Minute,
	func(ctx context.Context) (Profile, error) {
		return loadProfile(ctx, 42)
	})
```

- Aynı anahtar için eşzamanlı ıskalamalar tek `load` çağrısını paylaşır; hatalar cache'lenmez.
- Cache yazma hatası isteği düşürmez; değer yine döner.
- Aynı anahtar farklı `T` ile yüklenirse `ErrLoaderTypeMismatch` döner.

Önekle toplu silme için `cache.DeletePrefix` kullanılır; `MemoryStore` ve `SQLStore` bunu destekler:

```go
removed, err := cache.DeletePrefix(ctx, store, "user:42:")
```

- Önek eşleşmesi düzdür; `%` ve `_` SQL'de joker olarak yorumlanmaz.
- Boş önek `ErrEmptyKey`, desteklemeyen store `ErrUnsupported` döner.

## Storage

`storage.Disk` dosyaları kök dizin altında yönetir:

```go
disk, err := storage.NewLocal("storage/app")
if err != nil {
	return err
}
defer disk.Close()

if err := disk.Put(ctx, "avatars/42.png", data); err != nil {
	return err
}
file, err := disk.Open(ctx, "avatars/42.png")
```

- Yollar her zaman `/` ayırıcısıyla ve göreli verilir. Mutlak yol, `..`, ters eğik çizgi ve NUL `ErrInvalidPath` üretir.
- `Local` `os.Root` kullanır; kök dışına çıkan sembolik bağlantılar reddedilir. `List` öneke göre sıralı yollar döndürür ve var olmayan önek boş sonuçtur.
- `Put` üst dizinleri oluşturur. `Delete` olmayan dosyayı hata saymaz; `Open` dosyayı açar, kapatma çağırana aittir.
- `FS()` diski salt okunur `io/fs` görünümüyle sunar.

Medya servisi için `Stat` ve `OpenSeeker` opsiyonel arayüzleri kullanılır; `OpenSeeker` `io.ReadSeekCloser` döndürür:

```go
info, err := disk.Stat(ctx, "media/clip.mp4")
if err != nil {
	return err
}
file, err := disk.OpenSeeker(ctx, "media/clip.mp4")
if err != nil {
	return err
}
defer file.Close()
return c.SendContent("clip.mp4", info.ModTime(), file)
```

- `OpenSeeker` + `SendContent` HTTP Range/seek destekler; video gibi büyük dosyalar parça parça sunulur.
- `Disk` arayüzü değişmez; `Statter` ve `Seeker` opsiyonel arayüzlerdir.

## Mail

`mail.Message` RFC 5322 uyumlu gövde üretir. `Build` metin, HTML veya ikisini birlikte (`multipart/alternative`) kodlar; başlık ve adres enjeksiyonu reddedilir.

```go
message := mail.Message{
	From:    "Ada <ada@example.com>",
	To:      []string{"Bob <bob@example.com>"},
	Subject: "Merhaba",
	Text:    "düz metin",
	HTML:    "<p>HTML</p>",
}
payload, err := mail.Build(message)
```

Gönderim için sürücüler:

```go
transport, err := mail.NewSMTPMailer("smtp.example.com:587", "smtp.example.com",
	mail.WithSMTPAuth(smtp.PlainAuth("", "user", "pass", "smtp.example.com")),
	mail.WithSMTPTLS(&tls.Config{ServerName: "smtp.example.com"}),
	mail.WithSMTPTimeout(10*time.Second),
)
if err != nil {
	return err
}
if err := transport.Send(ctx, message); err != nil {
	return err
}
```

- `MemoryMailer` doğrulanmış mesajları derin kopyalayarak kaydeder; `Messages` ve `Clear` testlerde kullanılır.
- `SMTPMailer` dial, opsiyonel STARTTLS, opsiyonel auth, `MAIL`, `RCPT`, `DATA` ve `QUIT` akışını izler. TLS için `ServerName` boşsa `Host` kullanılır.
- `Bcc` yalnızca SMTP zarfında görünür; başlıklara yazılmaz.
- `From`, `To`, `Cc`, `Subject`, `Date`, `MIME-Version` ve içerik başlıkları rezervedir. CR/LF içeren değerler `ErrInvalidHeader` veya `ErrInvalidAddress` döner.

## Event

Event'ler ve tipli listener'lar yorumla bildirilir:

```go
//bracket:event user.registered
type UserRegistered struct {
	Email string
}

//bracket:listener user.registered
func SendWelcome(ctx context.Context, event *UserRegistered) error {
	return nil
}
```

Listener da container'dan çözülebilir; `bracket generate` container listener varsa `NewEvents()` yerine `NewEventsWith(container)` üretir:

```go
//bracket:listener user.registered -> @App.SendWelcome
func (a *App) SendWelcome(ctx context.Context, event *UserRegistered) error {
	return a.Mailer.Send(ctx, event.Email)
}
```

`bracket generate` bu bildirimlerden `events_gen.go` üretir:

```go
events, err := NewEvents()
if err != nil {
	return err
}
if err := events.DispatchUserRegistered(ctx, &UserRegistered{Email: "ada@example.com"}); err != nil {
	return err
}
if err := events.Dispatch(ctx, &UserRegistered{Email: "bob@example.com"}); err != nil {
	return err
}
```

- Event tipi struct olmalıdır; alias, generic tip ve metot dinleyicisi reddedilir.
- Listener tam olarak `func(context.Context, *EventTipi) error` imzasına sahip paket düzeyi bir fonksiyon olmalıdır.
- Listener'lar kayıt sırasıyla çalışır; ilk hata akışı durdurur ve `*event.ListenerError` döner. Panic `*event.PanicError` olur.
- Bilinmeyen event `*event.UnknownEventError`, nil payload `*event.NilEventError` döner. `Dispatch` tip anahtarlı bir switch kullanır; runtime reflection yoktur.
- `Events` ve `NewEvents` rezervedir. Üretilen import adlarıyla (`context`, `fmt`, `event`) çakışan tip/fonksiyon adları üretim hatasıdır.

## Queue

`queue.Queue` işleri ad ve bayt payload olarak saklar. İki varsayılan sürücü vardır:

```go
jobs, err := queue.NewFile("var/queue")
if err != nil {
	return err
}
defer jobs.Close()

id, err := jobs.Push(ctx, "mail.send", payload, 0)
```

SQL sürücüsü sabit `queue_jobs` tablosunu kullanır:

```go
jobs := queue.NewSQL(db)
if err := jobs.Ensure(ctx); err != nil {
	return err
}
```

Worker, handler'ları açıkça `map[string]queue.Handler` ile alır:

```go
worker := &queue.Worker{
	Queue: jobs,
	Handlers: map[string]queue.Handler{
		"mail.send": func(ctx context.Context, payload []byte) error {
			return send(ctx, payload)
		},
	},
	MaxAttempts:     5,
	RetryDelay:      time.Minute,      // 1m, 2m, 4m, ...
	MaxRetryDelay:   30 * time.Minute, // tavan
	Concurrency:     4,                // paralel iş
	DeadLetterQueue: deadLetter,       // tükenen işler buraya taşınır
	DeadLetterName:  "mail.dead",
	OnError: func(ctx context.Context, job *queue.Job, err error) {
		log.Printf("iş %s başarısız: %v", job.ID, err)
	},
}
if err := worker.Work(ctx); err != nil {
	return err
}
```

- `Push` gecikmeli iş kabul eder; `Reserve` hazır işi atomik olarak sahiplenir ve deneme sayacını artırır. Hazır iş yoksa `ErrEmpty` döner.
- Başarılı iş `Delete` ile silinir. Hata, `MaxAttempts` dolmadıysa `Release` ile yeniden kuyruğa alınır.
- Varsayılan backoff üsteldir: `RetryDelay`, `2×`, `4×` … şeklinde artar ve `MaxRetryDelay` ile sınırlanır. Kendi gecikmeniz için `Backoff(attempt, base)` verin.
- `MaxAttempts <= 0` varsayılan 3'tür. Bilinmeyen handler hemen, panik deneme sınırında işlenir ve hata `OnError` ile raporlanır.
- `DeadLetterQueue` verilirse tükenen veya bilinmeyen işler silinmek yerine ayrı kuyruğa taşınır (`DeadLetterName` ile ad değiştirilebilir, `OnDeadLetter` çağrılır). Dead-letter kuyruğu ayrı tutulmalıdır.
- `Concurrency` birden büyükse işler paralel çalışır; bir goroutine ölümcül hata alınca diğerleri iptal edilir ve ilk hata döner.
- `Worker.Run(ctx)`, kuyruk boşken `IdleDelay` (varsayılan 1 sn) bekleyip yeniden dener; süreç ömrü boyunca çalışır ve iptalde `ctx.Err()` döner. Tek seferlik boşaltma için `Work(ctx)` kullanılır.
- `File` işleri `pending` ve `reserved` dizinlerinde `.json` dosyaları olarak tutar; sahiplenme `os.Rename` ile atomiktir.
- `SQL` sahiplenmeyi transaction içinde koşullu `UPDATE` ile yapar. Payload `TEXT` sütununda base64'tür.
- Boş ad `ErrEmptyName`, geçersiz ad `ErrInvalidName`, geçersiz kimlik `ErrInvalidJobID`, bulunamayan iş `ErrNotFound` döner.

## Görseller

`github.com/Toolifya/bracket/imaging` yalnızca standart kütüphane ile boyut/format tespiti ve küçük resim üretir:

```go
data, err := file.Bytes(0)
if err != nil {
	return err
}

info, err := imaging.Detect(bytes.NewReader(data))
if err != nil {
	return err
}

thumb, err := imaging.Thumbnail(bytes.NewReader(data), 256, 256)
if err != nil {
	return err
}

jpegThumb, err := imaging.ThumbnailJPEG(bytes.NewReader(data), 256, 256, imaging.DefaultJPEGQuality)
if err != nil {
	return err
}
_ = info      // Width, Height, Format
_ = thumb     // PNG bytes
_ = jpegThumb // JPEG bytes
```

- `Thumbnail` en-boy oranını korur, bilinear ölçekler ve PNG döndürür; sınırların içindeki görseller yeniden kodlanır.
- `ThumbnailJPEG` aynı ölçeklemeyi yapar ve JPEG döndürür; `quality` 1-100 arasıdır, `0` için `DefaultJPEGQuality` (85) kullanılır. JPEG'de alfa olmadığı için saydam pikseller beyaz zemine yerleştirilir.
- Çözülen piksel sayısı 50 milyonu aşarsa `ErrImageTooLarge`, pozitif olmayan sınır `ErrInvalidSize`, geçersiz JPEG kalitesi `ErrInvalidQuality`, desteklenmeyen girdi `ErrUnsupportedFormat` döner.
- PNG, JPEG ve GIF çözücüleri paket içinde kayıtlıdır; başka biçimler için uygulama kendi decoder'ını ekleyebilir.

## Paylaşılan rate limit

Varsayılan `NewRateLimiter` süreç içi bellek store'u kullanır. Birden fazla örnek aynı sınırı paylaşacaksa `SQLRateLimitStore` bağlayın:

```go
store := middleware.NewSQLRateLimitStore(db)
if err := store.Ensure(ctx); err != nil {
	return err
}

limiter, err := middleware.NewRateLimiterWithStore(middleware.RateLimitConfig{
	Limit:  60,
	Window: time.Minute,
	Key:    middleware.ClientIPKey,
}, store)
if err != nil {
	return err
}
kernel.Use(limiter.Middleware())
```

- `SQLRateLimitStore` sabit `rate_limits` tablosunu kullanır ve koşullu `UPDATE` ile atomik sayaç tutar.
- Store hatası middleware'de `500` üretir; kapasite dolduğunda `RateLimitStoreFull` normal bir ret olarak `429` döner.
- `AllowContext` store hatasını çağırana iletir; `Allow` geriye dönük uyumludur.

## Zamanlanmış kuyruk işleri

`queue.Cron` beş alanlı cron ifadesini `scheduler` ile birleştirir ve işi kuyruğa atar:

```go
cron, err := queue.NewCron("cleanup", "0 3 * * *", payload)
if err != nil {
	return err
}

scheduled, err := scheduler.New(cron.Task(jobs))
if err != nil {
	return err
}
if err := scheduled.Run(ctx); err != nil {
	return err
}
```

- `cron.Task(q)` mevcut `scheduler` altyapısına bağlanır; iş sırası kuyruğa devredilir.
- `cron.PushIfDue(ctx, q, now)` elle/tek seferlik çalıştırma içindir; cron eşleşmezse `false` döner.
- `NewCron` adı ve ifadeyi doğrular, payload'ı kopyalar.

## Uçtan uca örnek

`examples/hello` referans uygulaması tüm alt sistemleri tek bir istekte birleştirir:

```bash
curl -X POST http://localhost:8080/features \
  -H 'Content-Type: application/json' \
  -d '{"name":"Ada","email":"ada@example.com"}'
```

`POST /features` sırasıyla event dağıtır, bellek cache'ine yazıp okur, geçici bir yerel diskte dosya yazar, memory mailer'a mesaj verir ve dosya kuyruğuna iş atıp worker ile tüketir. Geçici dizinler istek sonunda silinir; böylece örnek kalıcı kaynak bırakmaz. Başarılı yanıt:

```json
{
  "cached": "ada@example.com",
  "stored": "ada@example.com",
  "mails": 1,
  "processed": 1,
  "queue_size": 0,
  "registrations": 1
}
```

Gerçek uygulamada cache, storage ve queue nesneleri istek başına değil, uygulama ömrü boyunca container üzerinden paylaşılmalıdır.

## Paketler

| Paket | Sorumluluk |
|---|---|
| `github.com/Toolifya/bracket/http` | router, context, response, middleware, kernel, binding, dosya yükleme, statik servis, path üretimi, SSE |
| `github.com/Toolifya/bracket/auth` | PBKDF2 parola hashleme, imzalı token'lar, imzalı URL'ler, `User`, politika çözümü ve HTTP auth hataları |
| `github.com/Toolifya/bracket/session` | cookie-backed oturumlar, bellek ve SQL store'ları |
| `github.com/Toolifya/bracket/cache` | bellek ve SQL sürücülü TTL cache |
| `github.com/Toolifya/bracket/storage` | `os.Root` tabanlı yerel disk ve `io/fs` uyumu |
| `github.com/Toolifya/bracket/mail` | RFC 5322 mesaj oluşturma, memory ve `net/smtp` sürücüleri |
| `github.com/Toolifya/bracket/event` | tipli listener dispatcher'ı |
| `github.com/Toolifya/bracket/queue` | dosya ve SQL sürücülü iş kuyruğu, worker |
| `github.com/Toolifya/bracket/imaging` | standart kütüphane ile boyut tespiti, PNG/JPEG küçük resim |
| `github.com/Toolifya/bracket/metrics` | Prometheus uyumlu HTTP metrik registry'si |
| `github.com/Toolifya/bracket/tracing` | W3C `traceparent` ayrıştırma, context span taşıma ve middleware |
| `github.com/Toolifya/bracket/websocket` | RFC 6455 sunucu tarafı WebSocket (handshake, frame, ping/pong, close) |
| `github.com/Toolifya/bracket/view` | embed edilmiş şablonlar, layout/partial sözleşmesi ve güvenli render |
| `github.com/Toolifya/bracket/console` | komut arayüzü, registry çözümü ve yürütme |
| `github.com/Toolifya/bracket/scheduler` | cron ayrıştırma, görev doğrulama ve zamanlayıcı |
| `github.com/Toolifya/bracket/database` | bağlantı yönetimi, saf SQL builder'ları, sayfalama, migration runner, `MigrateFromEnv` |
| `github.com/Toolifya/bracket/validation` | üretilen doğrulamaların hata ve kural yardımcıları |
| `github.com/Toolifya/bracket/middleware` | standart middleware'ler (`Logger`, `RequestID`, `ClientIP`, `SecureHeaders`, `CSRF`, `RateLimiter`, `Timeout`, `BodyLimit`, `SignedURL`, `Compress`, `CORS`) |
| `github.com/Toolifya/bracket/cmd/bracket` | `bracket generate`, `new` ve `serve` CLI |
| `github.com/Toolifya/bracket/internal/annotation` | `//bracket:` yönergelerinin ortak ayrıştırıcısı |
| `github.com/Toolifya/bracket/internal/codegen` | route, URL, container, doğrulama, migration, komut, görev, politika, görünüm ve event üretim orkestrasyonu |
| `github.com/Toolifya/bracket/internal/console` | komut taraması ve registry üretimi |
| `github.com/Toolifya/bracket/internal/scheduler` | cron taraması ve görev registry üretimi |
| `github.com/Toolifya/bracket/internal/di` | container grafiği, config şeması ve kod üretimi |
| `github.com/Toolifya/bracket/internal/load` | paket ayrıştırma ve isteğe bağlı tip çözümleme |
| `github.com/Toolifya/bracket/internal/migrate` | migration taraması ve sıralı registry üretimi |
| `github.com/Toolifya/bracket/internal/policy` | `//bracket:policy` taraması ve `policies_gen.go` üretimi |
| `github.com/Toolifya/bracket/internal/views` | `//bracket:view` taraması ve `views_gen.go` üretimi |
| `github.com/Toolifya/bracket/internal/event` | `//bracket:event` ve `//bracket:listener` taraması, `events_gen.go` üretimi |
| `github.com/Toolifya/bracket/internal/routepattern` | router ve codegen'in ortak rota doğrulaması |
| `github.com/Toolifya/bracket/internal/validate` | validate etiketi taraması ve `Validate()` üretimi |
| `github.com/Toolifya/bracket/examples/hello` | uçtan uca örnek |

## Sürümleme ve API kararlılığı

`v1.0.0` itibarıyla dışa açık paketlerin ve üretilen kodun sözleşmeleri dondurulmuştur. Sürümleme [SemVer](https://semver.org/lang/tr/) ile yürütülür:

- **major** — geriye dönük uyumsuz API değişikliği. Üretilen `*_gen.go` dosyalarındaki dışa açık adlar ve imzalar da bu kapsamdadır.
- **minor** — geriye dönük uyumlu yeni yetenek ve API eklemeleri. Mevcut uygulamalar yeniden üretim yapmadan derlenmeye devam eder.
- **patch** — hata ve güvenlik düzeltmeleri; API imzası değişmez.

Bir sembol kaldırılacaksa önce en az bir minor sürüm boyunca Go'nun `Deprecated:` doc yorumuyla işaretlenir. Kaldırma bir sonraki major sürümde yapılır.

`internal/codegen/testdata/generated_api.txt`, generator'ların ürettiği dışa açık sözleşmenin anlık görüntüsüdür. `TestGeneratedAPIBackwardCompatibility` bu sözleşme bilinçli olmadan değişirse kırılır. Güncelleme yalnızca sürüm politikasına uygun bir değişiklikte ve şu komutla yapılır:

```bash
UPDATE_GENERATED_API=1 go test ./internal/codegen -run TestGeneratedAPIBackwardCompatibility -count=1
```

## Güvenlik

Framework güvenli varsayılanlar sağlar; ancak dağıtımın güvenliği uygulamanın sorumluluğudur.

- `BindJSON` ve `DecodeJSON` istek gövdesini varsayılan **10 MiB** ile sınırlar; aşım `413` döner. Daha dar bir sınır için `DecodeJSONLimit` kullanın. Content-Length yalanına güvenilmez; sınır okuma sırasında da uygulanır.
- `middleware.BodyLimit` tüm istek gövdelerine küresel bir üst sınır koyar; `Content-Length` aşımını handler çalışmadan, bilinmeyen uzunluktaki gövdeleri ise okuma sırasında `413` ile reddeder. Yüklenen dosyaların türü ve boyutu yine uygulama tarafından doğrulanmalıdır.
- Bilinmeyen hataların ayrıntıları istemciye sızdırılmaz; `DefaultErrorHandler` yalnızca genel `500` mesajı yazar, ayrıntı log'a gider.
- Session kimliği 32 rastgele bayttır ve yalnızca sunucu tarafında saklanır. Bilinmeyen çerez kabul edilmez; kimlik doğrulamasından sonra `Regenerate` çağrılmalıdır. Üretimde `WithSecure(true)` kullanın.
- Parolalar PBKDF2-HMAC-SHA256 ile 210.000 iterasyon, 16 bayt tuz ve 32 bayt anahtar kullanılarak hash'lenir; karşılaştırma sabit zamanlıdır.
- İmzalı token'lar HMAC-SHA256 kullanır ve sabit zamanlı doğrulanır; secret en az 32 rastgele bayt olmalı ve uygulama sırrı olarak saklanmalıdır.
- `auth.SignURL` ve `middleware.SignedURL` medya erişimini süreli HMAC imzasına bağlar. İmza kaçışlanmış yol ile kanonik query string üzerindedir; `sig` ve `exp` rezervedir. İmzalı URL'ler süresi dolana kadar tekrar oynatılabilir; hassas içerik için TTL'i kısa tutun.
- `websocket.Upgrader` varsayılan olarak aynı host origin'ini ister ve mesaj boyutunu 1 MiB ile sınırlar. `CheckOrigin` gevşetilirse CSRF benzeri cross-site bağlantı riski oluşur; `ReadLimit`'i uygulamanın ihtiyacına göre ayarlayın.
- Storage yolları `os.Root` altında çözülür; mutlak yol, `..`, NUL ve kök dışına çıkan sembolik bağlantılar reddedilir.
- Mail başlıkları CR/LF enjeksiyonuna karşı doğrulanır; Bcc yalnızca SMTP zarfında bulunur.
- Dosya yüklemeleri gövde sınırına tabidir; `File.Filename` dizin ve kontrol karakterlerinden arındırılır, `Save` mevcut dosyanın üzerine yazmaz ve `DetectContentType` HTML'i etkisizleştirir. Dosya türü ve boyutu uygulama tarafından ayrıca doğrulanmalıdır.
- SQL builder'ları tablo/sütun adlarını katı bir tanımlayıcı kuralıyla doğrular ve değerleri parametre olarak bağlar. Ham SQL parçası kullanan uygulama kodu bu güvenceden yararlanmaz.
- Queue iş adları ve kimlikleri doğrulanır; dosya sürücüsü sahiplenmeyi atomik `rename` ile yapar.
- `RequestID` gelen `X-Request-ID` değerini yalnızca 8–128 karakter ve güvenli karakter kümesiyle kabul eder; aksi hâlde kriptografik rastgele kimlik üretir.
- `SecureHeaders` katı varsayılan güvenlik başlıkları yazar. HSTS yalnızca HTTPS'te ve açıkça etkinleştirildiğinde eklenir; yanlış yapılandırılmış HSTS geliştirme ortamlarını kilitleyebilir.
- `CSRF`, oturum tabanlı senkronizasyon token'ı kullanır; token sabit zamanlı karşılaştırılır ve hata yanıtı token'ı sızdırmaz. Giriş sonrası `RotateCSRFToken` çağrılmalıdır.
- `RateLimiter` süreç içi ve sabit pencerelidir; `MaxEntries` ile bellek sınırlanır. Varsayılan anahtar `ClientIPKey`'dir ve `ClientIP` middleware'i yoksa `X-Forwarded-For`'a güvenmez. Çok örnekli dağıtımda `SQLRateLimitStore` gibi paylaşılan bir store kullanılmalıdır.
- Görsel işleme 50 milyon piksel sınırı uygular ve yalnızca bilinen biçimleri çözer; yüklenen dosya türü ve boyutu yine uygulama tarafından doğrulanmalıdır.
- `/metrics` ucu tanılama verisi sunar; üretimde özel ağa alınmalı veya kimlik doğrulamayla korunmalıdır. Metrik etiketleri rota desenini kullanır, ham yolu değil.
- Statik dosya servisi `os.Root` altında çözülür; dizin listelemesi kapalıdır ve kök dışına çıkan sembolik bağlantılar `404` döner.

Üretimde ayrıca HTTPS, HSTS'in doğru etkinleştirilmesi ve ters proxy güven sınırı uygulanmalıdır. `Kernel` güvenli varsayılan `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` ve `IdleTimeout` değerleriyle sunucu kurar; büyük yükleme veya akış kullanan uygulamalar bunları `ServerWith` ile ayarlamalıdır.

Ayrıntılı mimari ve yol haritası: [DESIGN.md](DESIGN.md).

## Geliştirme

```bash
go test ./...
go vet ./...
go generate ./examples/hello
```

Bağımlılık kontrolü:

```bash
go list -m all
# yalnızca: bracket
```

Benchmark'lar:

```bash
go test ./http ./cache ./event ./session ./middleware ./metrics ./tracing ./database ./validation ./imaging ./view -run '^$' -bench . -benchmem -count=5
```

Benchmark'lar router eşleştirmesini (statik, parametre, catch-all), tam kernel isteğini, JSON/form binding'i, statik dosya servisini, oturum yükle/kaydet'i, rate limiter'ı, metrik ve tracing middleware'lerini, SQL builder'ı, doğrulama yardımcılarını, thumbnail üretimini ve şablon render'ını kapsar. Sayılar makineye göre değişir; regresyon karşılaştırması için `-count=5` ve `benchstat` kullanılabilir.

Uçtan uca yük testi için `benchmarks/loadtest` (bombardier) kullanılabilir. Google Cloud Shell'de (2 vCPU, 50 bağlantı, 5 sn) ölçülen sonuçlar: `/health` ~17.2k, gzip ~15.9k, `/search` ~16.1k, statik ~10.9k, `/metrics` ~4.0k req/s; 483.676 istekte 0 hata. Yerel 4 çekirdek/8 iş parçacığı çalışmasında (server 0-3, bombardier 4-7, 200 bağlantı, 8 sn): `/health` ~35.3k, gzip ~32.6k, `/users/42` ~34.0k, `/search` ~21.0k, statik ~21.8k, `POST /echo` ~26.7k, `/metrics` ~6.5k req/s; **1.423.859 istekte 0 hata**. Ayrıntılar ve karşılaştırma: [benchmarks/loadtest/README.md](benchmarks/loadtest/README.md).

## Yol haritası

- `v1.0.0` — ✅ ilk kamuya açık sürüm: HTTP çekirdeği, derleme zamanı üretim, auth/session, DB/migration, cache/storage, queue/mail/event/scheduler, SSE/WebSocket, imzalı URL'ler, görsel işleme, metrik/tracing, CLI ve güvenilir proxy destekli `ClientIP`.
- `v1.1.0` — ✅ container tabanlı `@Controller.Method` handler'ları, `HTMLErrorHandler`, CSRF `Except`, etkileşimli `bracket new` şablonları ve çok dilli dokümantasyon.
- `v1.1.1` — ✅ `bracket.Version` sabiti ve dokümantasyon sürüm etiketleri yayınlanan sürümle eşitlendi.
- `v1.2.0` — ✅ container tabanlı console komutları (`CommandsWith`), `FormFileStream` ile akışlı yükleme ve `ErrNilWriter`.
- `v1.3.0` — ✅ `FormFilesStream` ile çoklu dosya akışı ve container tabanlı zamanlanmış görev/politika biçimleri (`SchedulesWith`, `PoliciesWith`, `CheckPolicyWith`).
- `v1.4.0` — ✅ tam SQL builder/dialect/tarama desteği, container event listener'ları, container'lı web şablonu ve CSRF dot-segment kaçış düzeltmesi.
- Sonraki sürümler — geriye uyumlu özellikler ve düzeltmeler; kırıcı değişiklikler yalnızca major sürümde.

İlk kamu sürümü öncesi iç kilometre taşları [DESIGN.md](DESIGN.md) ve [docs/internal-changelog.md](docs/internal-changelog.md) içinde korunur. Her modül eklenmeden önce `DESIGN.md` içinde sözleşmesi tanımlanır.

## Lisans ve katkı

Bracket **MIT lisansı** ile yayınlanır. Ayrıntılar için [LICENSE](LICENSE) dosyasına bakın.

- Katkı rehberi: [CONTRIBUTING.md](CONTRIBUTING.md)
- Güvenlik politikası: [SECURITY.md](SECURITY.md)
- Davranış kuralları: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
- Sürüm notları: [CHANGELOG.md](CHANGELOG.md)
- Statik dokümantasyon: [docs/index.html](docs/index.html) (Türkçe, İngilizce, Almanca, İspanyolca, Fransızca, Japonca ve Çince)
- Nasıl yapılır rehberi: [docs/howto.md](docs/howto.md)
