# Bracket Tasarımı

## 1. Amaç

Bracket, geliştirici deneyimini Go'nun derleme modeline taşıyan bir web framework'üdür. Runtime sihri yerine aynı ihtiyaçları derleme zamanında, açık kod üreterek karşılar.

Kurallar:

1. **Yalnızca standart kütüphane.** Üçüncü taraf import yoktur. Üretim kodu da test kodu da stdlib ile yazılır.
2. **Runtime reflection yok.** DI, route keşfi, doğrulama ve migration kaydı kod üretimiyle çözülür.
3. **Modülerlik.** Bir paket tek bir kavramı, bir dosya tek bir işi temsil eder. Bir dosya büyümeye başladığında yeni bir sorumluluğa bölünür.
4. **Açıklık.** Üretilen kod okunabilir, gofmt edilmiş ve commit edilebilir olmalıdır. Kullanıcı ne olduğunu görebilmelidir.
5. **Derleyici ilk savunma hattıdır.** Tip hataları, eksik handler'lar ve yanlış imzalar mümkün olduğunca `go build` sırasında yakalanır.

## 2. "Derleme Zamanı" Ne Demek?

Bracket'te derleme zamanı şu anlama gelir:

- Rotalar, controller metotları ve middleware'ler yorumlardan taranır.
- `bracket generate` bunları normal Go koduna çevirir.
- Üretilen `RegisterRoutes` fonksiyonu uygulama başlarken statik bir tablo kurar.
- İstek eşleştirmesi bu statik ağaç üzerinde yapılır; her istekte reflection veya dosya taraması yoktur.

Bu, HTTP isteklerinin derleme zamanında işlendiği anlamına gelmez. Anlamı şudur: **keşif ve bağlama derleme zamanına taşınmıştır.** Çalışma zamanında yalnızca önceden üretilmiş, tip güvenli kod çalışır.

Klasik runtime framework'lerinde route kaydı ve service container çözümlemesi çalışma zamanında yapılır. Bracket'te aynı bilgi üretilen Go kodunda sabittir.

## 3. Katmanlar

```
cmd/bracket            CLI giriş noktası (generate, new, serve)
internal/annotation    //bracket: yönergelerinin ortak ayrıştırıcısı
internal/codegen       route, container, validation, migration, komut, görev, politika, görünüm ve event üretim orkestrasyonu
internal/console komut taraması ve registry üretimi
internal/di            container grafiği, config şeması ve kod üretimi
internal/load          paket ayrıştırma ve tip çözümleme
internal/migrate migration taraması ve sıralı registry üretimi
internal/routepattern  router + codegen ortak desen ayrıştırıcısı
internal/scheduler cron taraması ve görev registry üretimi
internal/policy        //bracket:policy taraması ve policies_gen.go üretimi
internal/views         //bracket:view taraması ve views_gen.go üretimi
internal/event         //bracket:event ve //bracket:listener taraması, events_gen.go üretimi
internal/validate      validate etiketi taraması ve kod üretimi
internal/form          form etiketi taraması ve BindForm üretimi
console komut arayüzü ve registry yürütme
scheduler cron ayrıştırma ve görev yürütme
validation             üretilen doğrulamaların runtime yardımcıları
auth                   parola hashleme, imzalı token/URL'ler, kullanıcı ve politikalar
session                cookie-backed oturumlar ve store'lar
view                   embed edilmiş şablonlar, layout/partial sözleşmesi ve güvenli render
cache                  TTL cache store'ları (bellek ve SQL)
storage                os.Root tabanlı yerel disk ve io/fs uyumu
mail                   RFC 5322 mesaj üretimi, memory ve SMTP sürücüleri
event                  tipli listener dispatcher'ı
queue                  dosya/SQL sürücülü iş kuyruğu ve worker
http                   HTTP çekirdeği (tek dış yüzey)
middleware             stdlib tabanlı hazır middleware'ler
imaging                standart kütüphane tabanlı görsel yardımcıları
metrics                Prometheus uyumlu HTTP metrik registry'si
tracing                W3C traceparent tabanlı bağlam yayılımı
websocket              RFC 6455 sunucu tarafı WebSocket
examples/hello         referans uygulama
```

### 3.1 `internal/routepattern`

Router'ın ve kod üreticisinin aynı kuralları kullanması için tek doğrulama kaynağıdır. Desenleri segmentlere ayırır, parametre adlarını doğrular, catch-all konumunu denetler ve kanonik yolu üretir. Böylece codegen'in kabul ettiği bir desenin runtime'da panic üretmesi engellenir.

### 3.2 `http`

Tek bir dış API yüzeyi sunar. Dosya sorumlulukları:

| Dosya | İş |
|---|---|
| `method.go` | HTTP metot sabitleri |
| `handler.go` | `HandlerFunc` sözleşmesi |
| `middleware.go` | `Middleware` ve `Chain` |
| `route.go` | kayıtlı rota verisi |
| `router.go` | statik ağaç, ekleme ve eşleştirme |
| `register.go` | metot kısayolları |
| `group.go` | prefix ve middleware grubu |
| `context.go` | istek bağlamı, parametreler, locals, eşleşen rota, finalizer'lar |
| `response.go` | durum/kod sayan writer |
| `respond.go` | JSON, string, HTML, redirect, Bytes, Stream, Download, SendContent |
| `eventstream.go` | Server-Sent Events writer (`EventStream`, `Send`, `Comment`, `Retry`) |
| `cookie.go` | istek/yanıt çerezleri (`Cookie`, `SetCookie`, `DeleteCookie`) |
| `decode.go` | katı JSON çözümü |
| `bind.go` | JSON/form binding, multipart ayrıştırma |
| `file.go` | yüklenen dosya tipi, `FormFile`/`FormFiles`, güvenli kaydetme |
| `static.go` | `os.Root` tabanlı statik servis ve `StaticFS` |
| `status.go` | yaygın durum kodları |
| `errors.go` | HTTP hataları |
| `errorhandler.go` | varsayılan JSON hata gövdesi |
| `kernel.go` | router + middleware + hata yönetimi + yanıt finalizer'ları |
| `recovery.go` | panic yakalama |
| `server.go` | güvenli varsayılanlarla `http.Server` |
| `shutdown.go` | context tabanlı graceful shutdown (`Run`) |
| `std.go` | `net/http` uyarlaması |

Router statik segment > parametre > catch-all sırasıyla ilerler; statik dal çıkmaza girerse parametre dalına geri döner (backtracking). Eşleştirme metottan bağımsız yapılır, ardından uygun metot seçilir. Bu sayede yol eşleşip metot eşleşmediğinde `405` ve `Allow` üretilebilir.

`Context.EventStream` `text/event-stream` yanıtı başlatır. `Send`/`SendWithID` olayları, `Comment` keep-alive satırlarını, `Retry` istemcinin yeniden bağlanma süresini yazar. `string`, `[]byte` ve `json.RawMessage` ham; diğer değerler JSON olarak kodlanır. Çok satırlı veriler birden fazla `data:` satırına bölünür, her olay flush edilir ve yazımlar mutex ile serileştirilir. `Compress` SSE'yi sıkıştırmaz; uzun ömürlü akışlarda `WriteTimeout` negatif olmalıdır.

### 3.3 `internal/annotation`

`Args` ve `Has`, `//bracket:` ile başlayan yönergeleri ortak kurallarla ayrıştırır: yönerge adından sonra boşluk gelmelidir, satır `//` ile başlamalıdır ve argümanlar kırpılır. Böylece route, container ve config tarayıcıları aynı sözdizimini paylaşır.

### 3.4 `internal/codegen`

- `annotation.go`: `//bracket:route` satırını ayrıştırır, handler/middleware ifadelerini `go/parser` ile sözdizimsel olarak doğrular.
- `scan.go`: ortak paket yükleyicisiyle aktif dosyaları bulur, yorumları tarar, yinelenen rotaları kaynak konumuyla raporlar.
- `render.go`: `go/format` ile gofmt edilmiş `routes_gen.go` üretir.
- `urls.go`: `name=` verilen rotalar için `urls_gen.go` üretir; path parametrelerini Go parametrelerine çevirir ve `http.PathFor` çağrıları yazar. Ad yoksa dosya silinir.
- `generate.go`: route, URL ve container üretimini birlikte yürütür, `-check` akışını ve bayat dosya temizliğini yönetir.
- `write.go`: aynı dizinde geçici dosya + rename ile atomik yazma.

### 3.5 `internal/load`

Paket keşfini `go/build` ile yapar; böylece modül dışındaki dizinlerde de yalnızca route taraması çalışabilir. `EnsureTypes` çağrıldığında `go list -deps -export` çıktısındaki export verileriyle `go/types` denetimi yapar. DI ve config taraması tip bilgisine yalnızca annotation varsa ihtiyaç duyar. `bracket generate`, üretilen dosyaları yüklemeden dışlar; böylece bozuk `*_gen.go` çıktısı yeniden üretimi engellemez.

### 3.6 `internal/di`

- `model.go`: container düğümleri, config şeması ve sonuç modeli.
- `scan.go`: `//bracket:provide`, `//bracket:inject` ve `//bracket:config` bildirimlerini toplar; imza ve etiket kurallarını doğrular.
- `config.go`: desteklenen config tiplerini, varsayılan değerleri ve `env`/`required`/`default` etiketlerini işler.
- `graph.go`: eksik sağlayıcıyı, yinelenen sağlayıcıyı ve döngüyü kaynak konumuyla raporlar; topolojik sırayı üretir.
- `types.go`: kanonik tip anahtarları ve çakışmasız container alan adları.
- `render.go`, `render_config.go`: gofmt edilmiş `container_gen.go` ve config yükleyicisini üretir.
- `imports.go`: üretilen dosyanın import takma adlarını çakışmasız yönetir.

Üretilen sözleşme:

```go
type Container struct { ... }

func NewContainer() (*Container, error)
```

Container bir service locator değildir; alanlar yalnızca uygulama başlangıcında açıkça okunur.

### 3.7 `internal/validate`, `internal/form` ve `github.com/Toolifya/bracket/validation`

`internal/validate`, `validate` etiketi taşıyan paket düzeyindeki struct'ları bulur. Tip bilgisi yalnızca en az bir etiket varsa çözülür. Kurallar derleme zamanında ayrıştırılır; desteklenmeyen tip veya kural kaynak konumuyla raporlanır. `render.go`, her tip için `func (value *T) Validate() error` üreten `validate_gen.go` dosyasını oluşturur.

`internal/form`, `form` etiketi taşıyan paket düzeyindeki struct'ları bulur. Tip bilgisi yalnızca en az bir etiket varsa çözülür; desteklenmeyen tip veya yinelenen form adı kaynak konumuyla raporlanır. `render.go`, her tip için `func (value *T) BindForm(form url.Values) error` üreten `bind_gen.go` dosyasını oluşturur. Body/query birleştirmesi, limitler ve hata eşlemesi runtime `http.BindForm` tarafındadır.

`github.com/Toolifya/bracket/validation` yalnızca runtime yardımcılarını içerir:

- `Errors` ve `FieldError`: sıralı alan hataları.
- `Length`: Unicode karakter sayısı.
- `Email`: `net/mail` tabanlı adres doğrulaması.
- `URL`: scheme ve host içeren mutlak URL doğrulaması.
- `UUID`: kanonik 8-4-4-4-12 UUID doğrulaması.
- `Collect`: iç içe `Validate` hatalarını alan yolu önekiyle üst listeye ekler.

Üretilen kod bu paketi import eder; kural koşulları ve mesaj metinleri generated dosyada sabittir.

- Hata anahtarı önce `json`, sonra `form` etiketi, ikisi de yoksa Go alan adıdır.
- `required` olmayan alanlarda diğer kurallar yalnızca alan sıfır/boş değilse çalışır; zorunlu sayısal/metin alanlarında `min`/`max` için `required` eklenmelidir.

### 3.8 `middleware`

Çekirdekten bağımsız, `github.com/Toolifya/bracket/http` üzerine kurulu hazır davranışlar: `Logger`, `RequestID`, `SecureHeaders`, `CSRF`, `RateLimiter`, `Timeout`, `BodyLimit`, `SignedURL`, `Compress` ve `CORS`. Yeni davranışlar aynı middleware sözleşmesiyle eklenir.

`Compress`, `Accept-Encoding` başlığını `q` değerleri ve `*` ile ayrıştırıp sunucu tercih sırasına göre bir `Compressor` seçer. Yerleşik `Gzip` ve `Deflate` codec'leri writer'ları `sync.Pool` ile yeniden kullanır (istek başına ~1 MB ayırmak yerine); uygulama Brotli gibi bir encoder'ı `Compressor`/`CompressedWriter` adaptörüyle bağlayabilir ve framework bağımlılıksız kalır. Metin/JSON/JS/XML/SVG sıkıştırılır; ikili içerik, Range, `HEAD`, `204/304`, SSE ve zaten kodlanmış yanıtlar atlanır. `Content-Length` kaldırılır, `Vary: Accept-Encoding` eklenir. Encoder `Context.OnFinish` ile, hata/panic yönetiminden sonra kapatılır.

`ClientIP`, güvenilir proxy listesine göre istemci adresini çözer. `X-Forwarded-For` (veya özel başlık) yalnızca doğrudan eş güvenilir bir proxy ise okunur; zincir sağdan sola yürünür ve ilk güvenilmeyen adres seçilir. IPv4, IPv6, port ve tırnaklı değerler normalize edilir. Sonuç `ClientIPFrom` ile okunur; `ClientIPKey` bu değeri otomatik kullandığı için `RateLimiter` ters proxy arkasında doğru anahtarla çalışır.

`RateLimiter` bir `RateLimitStore` üzerinde çalışır. `MemoryRateLimitStore` süreç içi varsayılandır; `SQLRateLimitStore` sabit `rate_limits(bucket, hits, reset_at)` tablosuyla birden fazla sürecin aynı sınırı paylaşmasını sağlar. `NewRateLimiterWithStore` özel store bağlar; `AllowContext` store hatasını çağırana iletir.

`BodyLimit` istek gövdesine bayt cinsinden üst sınır koyar. `Content-Length` sınırı aşıyorsa handler çalışmadan `ErrBodyTooLarge` döner; bilinmeyen veya yanlış bildirilmiş uzunluklarda gövde okuyucusu sınırı aşan ilk baytta aynı hatayı üretir. Böylece `Content-Length` yalanına güvenilmez. Sınır tam baytında gövde EOF'a ulaşır; fazladan bayt için okuma reddedilir. `BindJSON` ve `BindForm` kendi varsayılan sınırlarını korur; `BodyLimit` onların yerine geçmez, üstlerine ek bir güvenlik katmanı koyar.

`SignedURL` medya gruplarını `auth.SignURL` imzasına bağlar. Doğrulama `c.Request.URL.RequestURI()` üzerinden yapılır; eksik, kurcalanmış veya süresi dolmuş imzalar ayrıntı sızdırmadan `403` döner. Boş secret `500` üretir. `SignedURLWith(SignedURLConfig{Now: ...})` deterministik test saati verir.

### 3.9 `auth`, `session` ve `internal/policy`

Auth iki katmandan oluşur. `github.com/Toolifya/bracket/auth` runtime yardımcılarını taşır:

- `password.go`: PBKDF2-HMAC-SHA256 hash/verify. Kodlanmış biçim `pbkdf2-sha256$<iterasyon>$<rawurl-tuz>$<rawurl-anahtar>`; parametreler hash'in içinde taşınır. Varsayılan 210000 iterasyon, 32 bayt anahtar ve 16 bayt tuzdur. Bozuk veya desteklenmeyen hash `ErrInvalidHash`, hatalı `Hasher` parametresi `ErrInvalidHashParams` döner.
- `token.go`: HMAC-SHA256 imzalı `SignToken`/`VerifyToken`/`VerifyTokenAt`. `exp`/`iat` rezerve claim'lerdir; `ttl <= 0` süresiz token üretir. İmza `hmac.Equal` ile sabit zamanlı doğrulanır; boş secret `ErrEmptyTokenSecret`, süre aşımı `ErrExpiredToken`, bozuk yapı `ErrMalformedToken`, yanlış imza `ErrInvalidToken` döner.
- `url.go`: `SignURL`/`VerifyURL`/`VerifyURLAt` yola `exp`/`sig` query parametreleri ekleyerek süreli medya URL'leri üretir ve doğrular. İmza kaçışlanmış yol ile kanonik query string'i kapsar; `sig` parametresi imzadan çıkarılır, fragment imzaya girmez. Boş secret `ErrEmptyURLSecret`, bozuk yapı `ErrMalformedURL`, yanlış imza `ErrInvalidURLSignature`, süre aşımı `ErrExpiredURL` döner.
- `user.go`: `User{ID, Roles, Claims}`, `HasRole`, `Claim`.
- `policy.go`: `Policy`, `Check`, `NewPolicy`, `Authorize` ve `UnknownPolicyError`.
- `errors.go`: `ErrUnauthenticated` (401), `ErrForbidden` (403) ve mesajlı üreticiler.

`internal/policy` yalnızca `//bracket:policy` taramasını, imza doğrulamasını ve `policies_gen.go` üretimini yapar. Tüm politikalar düzse üretilen dosya uygulama paketinde şu sözleşmeyi açar:

```go
var Policies = []auth.Policy{ auth.NewPolicy("admin", AdminPolicy) }

func CheckPolicy(ctx context.Context, user *auth.User, name string) error
```

`//bracket:policy admin -> @App.AdminPolicy` biçiminde container politikası varsa bunun yerine `PoliciesWith(container *Container)` ve `CheckPolicyWith(ctx, container, user, name)` üretilir.

Politika gövdesi uygulama kodudur; `auth.Authorize` politikayı ada göre çözer ve bilinmeyen adda `*auth.UnknownPolicyError` döndürür. `Policies`, `CheckPolicy`, `PoliciesWith` ve `CheckPolicyWith` adları rezervedir.

`github.com/Toolifya/bracket/session` sunucu tarafı oturumları yönetir:

- `Store` arayüzü `Load`, `Save` ve `Delete` metotlarını taşır. `MemoryStore` geliştirme/test, `SQLStore` `database/sql` içindir. SQL store `sessions(id VARCHAR(64) PRIMARY KEY, data TEXT NOT NULL, expires_at BIGINT NOT NULL)` tablosunu kullanır; `Ensure(ctx)` tabloyu oluşturur.
- `Manager` çerez adını, TTL'i, yolunu, `Secure` ve `SameSite` niteliklerini yapılandırır. Varsayılanlar: `bracket_session`, 2 saat, `/`, `HttpOnly`, `SameSite=Lax`.
- Kimlik 32 rastgele baytın raw URL-safe base64 kodudur. Bilinmeyen veya biçimsiz çerez yeni kimlik üretir; böylece istemcinin seçtiği kimlik doğrudan benimsenmez. Oturum sabitlemesine karşı kimlik doğrulamasından sonra `Regenerate` çağrılmalıdır.
- `Session` metotları: `ID`, `Get`, `String`, `Set`, `Delete`, `Clear`, `Data`, `Changed`, `Save`, `Regenerate`, `Destroy`, `Flash`, `GetFlash`, `Flashes`. Flash değerleri yalnızca bir sonraki isteğe taşınır ve middleware her istek sonunda rotasyon yapar. Veri JSON uyumlu olmalıdır; store sınırında JSON ile kopyalanır.
- `Middleware` isteğe oturumu bağlar, yeni oturumun çerezini handler çalışmadan önce yazar ve handler sonunda değişiklikleri store'a kaydeder. `From(c)` oturumu döndürür. Çerez başlıkları yanıt gövdesinden önce yazılmalıdır; bu nedenle `Destroy` ve `Regenerate` yanıt yazılmadan çağrılmalıdır.

### 3.10 `github.com/Toolifya/bracket/view` ve `internal/views`

Görünüm katmanı `html/template` üzerine kuruludur. Şablonlar uygulama binary'sine `embed` ile gömülür; çalışma zamanında disk taranmaz.

`github.com/Toolifya/bracket/view` runtime API'si:

- `File{Name, Path}`: bir şablon adı ve `fs.FS` içindeki yolu.
- `Spec{Layout, Partials, Pages}`: layout dosyası, partial listesi ve sayfa listesi. Yollar açıkça verilir; paket runtime'da dizin taramaz.
- `New(fsys, spec, options...)`: her sayfayı layout ve partial'larla birlikte önceden derler. `WithFuncs(template.FuncMap)` özel şablon fonksiyonlarını ekler.
- `Engine.Render(c, status, name, data)`: sayfayı önce belleğe çalıştırır; hata varsa yanıta hiçbir şey yazmaz. Başarıda `text/html; charset=utf-8`, durum kodu ve gövdeyi yazar.
- `Engine.RenderWriter(w, name, data)`: HTTP dışı kullanım ve testler için doğrudan render.
- `Engine.Names` ve `Engine.Has`: üretilen sayfa adlarını sorgular.

Sözleşmeler:

- Layout, `"layout"` adlı şablondur ve sayfa gövdesini `{{template "content" .}}` ile basar. Layout yoksa `Spec.Layout` boş bırakılır ve her sayfa doğrudan çalıştırılır.
- Partial'lar kendi `Name` değerleriyle kaydedilir; layout veya sayfa `{{template "partials/nav" .}}` ile çağırır.
- Sayfa kaynağı layout'a gömülen gövdedir; sayfa dosyasına ayrıca `{{define "content"}}` yazılmaz.
- `html/template` otomatik kaçışı varsayılandır. `template.HTML` gibi güven sınırlarını aşan yardımcılar framework tarafından sağlanmaz.
- Bilinmeyen sayfa `*UnknownViewError`, eksik/bozuk şablon `*TemplateError`, yürütme hatası `*RenderError` döndürür.
- Aynı adlı sayfa/partial, boş ad, `layout`/`content` rezerve adları ve geçersiz `fs` yolu `ErrInvalidSpec` üretir.

`internal/views` kod üretimi:

- Uygulama kökünde sabit `views/` dizini kullanılır.
- Her `//bracket:view NAME` bildirimi `views/NAME.html` sayfasına karşılık gelir. `NAME` harf, rakam, `_`, `.`, `-`, `:` ve iç yol ayırıcısı `/` içerebilir; `..`, boş segment, `partials/` öneki ve `layout` adı reddedilir.
- `views/layout.html` zorunludur; `views/partials/**/*.html` özyinelemeli olarak partial kabul edilir.
- Üretilen `views_gen.go`, `//go:embed all:views` ile dizini (alt çizgi ve nokta ile başlayan dosyalar dahil) binary'ye gömer ve açık `view.Spec` ile şu sözleşmeyi açar:

```go
func NewViews() (*view.Engine, error)
func NewViewsWith(options ...view.Option) (*view.Engine, error)
```

`NewViews`, `NewViewsWith` ve `bracketViewFiles` adları rezervedir. Hiç `//bracket:view` yoksa dosya üretilmez ve eski çıktı temizlenir.

### 3.11 `github.com/Toolifya/bracket/imaging`

Standart kütüphane ile görsel yardımcıları sunar; `github.com/Toolifya/bracket/http` bu pakete bağımlı değildir, böylece görsel işlemeyen uygulamalar decoder maliyetini taşımaz.

- `Detect(io.Reader) (Info, error)`: yalnızca başlığı okuyarak genişlik, yükseklik ve biçim döndürür.
- `Thumbnail(io.Reader, maxWidth, maxHeight) ([]byte, error)`: en-boy oranını koruyan bilinear ölçekleme yapar ve PNG döndürür. Sınır içindeki görseller yeniden kodlanır.
- `ThumbnailJPEG(io.Reader, maxWidth, maxHeight, quality) ([]byte, error)`: aynı ölçekleme yolunu kullanır ve JPEG döndürür. `quality` 1-100 arasıdır; `0` için `DefaultJPEGQuality` (85) kullanılır. Saydam pikseller JPEG'de alfa olmadığı için beyaz zemine yerleştirilir.
- PNG, JPEG ve GIF decoder'ları paket içinde kayıtlıdır. 50 milyon piksel üstü görseller `ErrImageTooLarge`, pozitif olmayan sınır `ErrInvalidSize`, geçersiz JPEG kalitesi `ErrInvalidQuality`, desteklenmeyen girdi `ErrUnsupportedFormat` döndürür.
- Renk kanalları alfa-premultiplied `RGBA()` değerleri üzerinden harmanlanır; PNG çıktısı `image.RGBA` olarak kodlanır.

### 3.12 `github.com/Toolifya/bracket/metrics`

Bağımlılıksız, eşzamanlı güvenli bir HTTP metrik registry'si sunar. `Registry.Middleware` istekleri ölçer, `Registry.Handler` Prometheus metin formatını yazar.

- `http_requests_total{method,route,status}` sayacı, `http_request_duration_seconds` histogramı (le bucket'ları + sum/count) ve `http_active_requests` gauge'ı üretilir.
- `route` etiketi `Context.Route()` üzerinden eşleşen desendir; ham yol etiketlenmez. Eşleşmeyen istekler `unmatched`, 404 durumu ile raporlanır.
- `DefaultBuckets` histogram sınırlarını verir; registry oluşturulurken kopyalanır. `Reset` testler için sayaçları temizler.
- Çıktı deterministik sıralıdır, etiket değerleri Prometheus kurallarına göre kaçışlanır ve `text/plain; version=0.0.4` ile sunulur.
- Handler bir yetkilendirme katmanı değildir; `/metrics` üretimde korunmalıdır.

### 3.13 `github.com/Toolifya/bracket/tracing`

W3C Trace Context ile bağımlılıksız iz yayılımı sağlar.

- `SpanContext{TraceID, SpanID, Sampled}`; `Parse`/`Header` `traceparent` biçimini doğrular ve üretir. Yalnızca `00` sürümü, 32/16 karakterlik sıfır olmayan hex kimlikler ve geçerli flag'ler kabul edilir.
- `New` yeni iz+span, `NewSpan` aynı izde yeni span üretir. `WithContext`/`FromContext` span'ı `context.Context` üzerinde taşır.
- `Middleware` gelen geçerli başlığı sürdürür, aksi halde yeni iz başlatır; istek context'ine span yazar ve varsayılan olarak `X-Trace-ID` yanıt başlığını ekler. `MiddlewareWith(Config{ResponseHeader})` başlığı değiştirir veya kapatır.
- Kimlik üretimi `crypto/rand` kullanır; başarısızlıkta middleware `500` döner.

### 3.14 `github.com/Toolifya/bracket/websocket`

RFC 6455 sunucu tarafı, yalnızca standart kütüphaneyle uygulanır. İstemci tarafı ve HTTP/2 WebSocket (RFC 8441) kapsam dışıdır.

- `Upgrader.Upgrade(http.ResponseWriter, *http.Request)` GET, `Connection: Upgrade`, `Upgrade: websocket`, `Sec-WebSocket-Version: 13` ve 16 baytlık `Sec-WebSocket-Key` doğrular; `Sec-WebSocket-Accept` hesaplar ve `http.ResponseController` ile bağlantıyı devralır.
- `SetReadLimit` yerine `Upgrader.ReadLimit` kullanılır; varsayılan 1 MiB'dir. `Subprotocols` istemci sırasına göre seçilir. `CheckOrigin` nil ise `Origin` host'u `Host` ile eşleşmelidir; `Origin` yoksa istemci tarayıcı dışı kabul edilir.
- `Conn.ReadMessage` tek okuyucu tarafından çağrılmalıdır; parçalı veri, ping/pong ve close çerçevelerini yönetir, metin UTF-8'ini doğrular. `WriteMessage`, `WriteText`, `WriteBinary`, `WritePing` ve `WritePong` eşzamanlı yazıma uygundur.
- `Close`/`CloseWithCode` close çerçevesi yazar; `CloseError` karşı taraftan gelen kodu taşır. Protokol ihlalleri `1002`, aşırı boyut `1009`, geçersiz UTF-8 `1007` close koduyla kapatılır.
- `http.ResponseWriter.Hijack` yanıtı `101` olarak işaretler; böylece kernel hijack sonrası hata gövdesi yazmaz. `Compress` hijack'i devreder ve WebSocket yanıtlarını sıkıştırmaz.

## 4. Annotation Grameri

Tüm yönergeler `//bracket:` ile başlar. Route yorumları bir bildirime bağlı olmak zorunda değildir; container ve config yönergeleri bildirimin doc yorumuna yazılır. Aynı bildirimde birden fazla yönerge birleştirilemez.

### 4.1 Route

```
//bracket:route METHOD /desen -> handler [name=ad] [middleware...]
```

- `METHOD` büyük harfe çevrilir; RFC token karakterleriyle sınırlıdır.
- `/desen` `internal/routepattern` ile doğrulanır.
- `->` isteğe bağlıdır; okunabilirlik için önerilir.
- `handler` ya boşluksuz bir Go ifadesidir (`users.Show`, `requireJSON`, `mw()`) ya da `@Controller.Method` biçiminde container tarafından çözülen bir metottur. `@` handler için controller tipi `//bracket:provide` veya `//bracket:inject` ile container'da bulunmalıdır.
- `middleware...` soldan sağa dıştan içe sıralanır; ilk yazılan en dıştaki middleware'dir.
- `name=ad` isteğe bağlıdır. Ad `[A-Za-z][A-Za-z0-9_.-]*` biçiminde olmalı ve paket içinde tekil olmalıdır; metot adı PascalCase'e çevrilir (`user.show` → `UserShow`).
- Yorumlar bir bildirime bağlı olmak zorunda değildir; dosya içinde serbest durabilir.
- Aynı paket içinde aynı metot + kanonik desen ikinci kez tanımlanamaz.

Üretilen dosyanın sözleşmesi:

```go
func RegisterRoutes(r *http.Router)
```

Bu ad rezerve edilmiştir. Uygulama `main` içinde router oluşturup bu fonksiyonu çağırır.

Pakette `@Controller.Method` handler varsa ayrıca şu üretilir:

```go
func RegisterRoutesWith(r *http.Router, container *Container)
```

`RegisterRoutes`, `NewContainer()` ile bir container oluşturup `RegisterRoutesWith` çağırır; böylece mevcut çağrılar çalışmaya devam eder. Container'ı zaten kuran uygulamalar `RegisterRoutesWith` kullanmalıdır. `@Controller` bulunamazsa üretim kaynak konumuyla hata verir.

Adlandırılmış rotalar için ayrıca `urls_gen.go` üretilir:

```go
type URLs struct{}

func (URLs) UserShow(id string) string
func (URLs) File(path string) string
```

- Metot parametreleri rota parametrelerinden türetilir; Go anahtar sözcükleri ve geçersiz adlar `p` önekiyle düzeltilir.
- Gövde `http.PathFor` çağırır. Tek segmentler `url.PathEscape`, catch-all değerleri segment segment kaçışlanır.
- `URLs` tip adı ve metot adları üretim tarafından sahiplenilir; paket düzeyinde çakışan kullanıcı bildirimi derleme hatası verir.
- Adlandırılmış rota yoksa dosya üretilmez ve varsa eski `urls_gen.go` silinir.

### 4.2 Container

```
//bracket:provide
func NewUserRepository(logger *slog.Logger) *UserRepository

//bracket:inject
type UserService struct {
	Repo   *UserRepository
	Logger *slog.Logger
}
```

`provide` kuralları:

- Yalnızca paket düzeyindeki fonksiyonlara uygulanır; metot, generic fonksiyon ve variadic imza desteklenmez.
- Dönüş `T` veya `(T, error)` olmalıdır. İkinci sonuç `error` değilse üretim durur.
- Parametreler sırayla container'dan çözülür; her parametre tipi için tam olarak bir sağlayıcı bulunmalıdır.
- Tip kimliği paket yoluyla kanoniktir; aynı adlı farklı paket tipleri karışmaz.

`inject` kuralları:

- Yalnızca struct tiplerine uygulanır.
- Her alan, alan tipini sağlayan düğümle doldurulur; `inject:"-"` alanı atlanır.
- Üretilen kod aynı pakette olduğu için dışa aktarılmayan alanlar da doldurulabilir.
- Alan başına sağlayıcı yoksa üretim, alanın kaynak konumuyla hata verir.

Container kuralları:

- Her tip için tek sağlayıcı vardır; yinelenen sağlayıcı üretim hatasıdır.
- Grafik topolojik sıraya konur; döngü `A -> B -> A` biçiminde raporlanır.
- Lifetime başlangıçta singleton'dır; her değer `NewContainer` içinde bir kez kurulur.
- `*slog.Logger` yerleşik sağlayıcıdır. Kullanıcı aynı tipi sağlarsa yerleşik sağlayıcı devre dışı kalır.
- `Container` ve `NewContainer` adları rezerve edilmiştir.
- Annotation'lar kaldırıldığında eski `container_gen.go` üretim sırasında silinir.

### 4.3 Config

```
//bracket:config
type Config struct {
	Addr    string        `env:"ADDR" default:":8080"`
	Debug   bool          `env:"DEBUG" default:"false"`
	Timeout time.Duration `env:"TIMEOUT" required:"true"`
}
```

- Paket başına en fazla bir config tipi tanımlanır.
- Her alanın `env` etiketi olmalıdır; `env:"-"` alanı yok sayar.
- Desteklenen tipler: `string`, `bool`, `int`, `int64`, `uint64`, `float64`, `time.Duration`.
- `default` ve `required:"true"` aynı alanda kullanılamaz.
- Varsayılan değerler üretim zamanında ayrıştırılır; geçersiz varsayılan üretim hatasıdır.
- Zorunlu alan boşsa `NewContainer` hata döner; ayrıştırma hataları alan adıyla birlikte döner.
- Config struct'ı `*Config` olarak container'a otomatik kaydedilir; config yükleyicisi `NewContainer` içinde çağrılır.

### 4.4 Validation

```
type CreateUser struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}
```

- `validate` etiketi taşıyan paket düzeyindeki struct'lar için `Validate() error` üretilir.
- Desteklenen kurallar: `required`, `min=N`, `max=N`, `len=N`, `email`, `url`, `uuid`, `gt=N`, `gte=N`, `lt=N`, `lte=N`, `eqfield=Alan`, `nefield=Alan`, `nested`.
- `min`/`max`; string, sayı, slice, map ve nested slice için; `len`; string, slice, map ve nested slice için; `email`/`url`/`uuid` yalnızca string için geçerlidir.
- `gt`/`gte`/`lt`/`lte` yalnızca sayı alanları içindir. `eqfield`/`nefield` aynı karşılaştırma ailesindeki (string, bool veya sayı) iki alanı karşılaştırır.
- `required` boş/sıfır değeri reddeder; bool alanı için `true` bekler. Slice/map için boşluk, pointer/interface için `nil` reddedilir.
- Zorunlu olmayan bir alan boşsa diğer kurallar atlanır; böylece opsiyonel alanlar kolayca tanımlanır.
- Alan yolu varsa `json` etiketinden, yoksa Go alan adından gelir. `validate:"-"` alanı atlar.
- Aynı kural iki kez yazılamaz; bilinmeyen kural, geçersiz sayı, bilinmeyen referans alanı veya uyumsuz tip üretim hatasıdır.
- `nested` kuralı, değer/pointer/slice/slice-of-pointer alt tiplerin `Validate() error` metodunu çağırır. Pointer `nil` ve slice içindeki `nil` öğeler atlanır; alt hatalar `address.city`, `items[0].name` biçiminde birleştirilir.
- Aynı pakette `validate` etiketi taşıyan tipler üretilecek `Validate` metodu üzerinden tanınır; farklı paketlerde elle yazılmış `Validate() error` metodu gerekir.
- Generic tipler ve aynı tip için elle yazılmış `Validate` metodu desteklenmez.
- Üretilen `Validate`, `validation.Errors` döndürür. HTTP katmanı bu hatayı `422` ve `fields` gövdesiyle eşler.

`http.Context.BindJSON`, katı JSON çözümünden sonra hedef `Validate` metodunu çağırır. JSON hatası `400`, doğrulama hatası `422` olur. Özel `ErrorHandler` kullanılırsa alan eşlemesi uygulama sorumluluğundadır.

### 4.4.1 Form binding

`form` etiketi taşıyan paket düzeyindeki struct tipleri için `bind_gen.go` içinde `func (value *T) BindForm(form url.Values) error` üretilir. Etiketin ilk virgül öncesi adı form alanı adıdır; boş ad Go alan adına düşer, `form:"-"` alanı dışlar ve virgülden sonraki seçenekler yok sayılır.

- `http.Context.BindForm` ve `BindFormLimit`, gövde değerlerini query değerlerinden önce birleştirir; aynı anahtar için gövde kazanır ve query değerleri sonuna eklenir.
- Desteklenen tipler: `string`, `bool`, işaretli/işaretsiz tam sayılar, `float32`/`float64`, bu tiplerin yerel adlandırılmış karşılıkları, bunların pointer ve slice türleri. Struct, map, interface, array ve iç içe pointer/slice üretim hatasıdır.
- Boş veya eksik sayı/bool değeri alanı sıfırlar ve hata üretmez; pointer nil olur. Sayı/bool slice türlerinde boş öğeler atlanır; string slice türleri boş string değerini korur.
- `bool` için büyük/küçük harf duyarsız `1`, `true`, `on`, `yes`, `0`, `false`, `off`, `no` kabul edilir. `float` değerlerinde `NaN` ve `Inf` reddedilir.
- Gövde varsa `application/x-www-form-urlencoded` veya `multipart/form-data` kabul edilir; diğer içerik türleri `415`, bozuk query/gövde `400`, limit aşımı `413`, doğrulama hatası `422` olur.
- Multipart gövde, sınırlı okuma sonrası `mime/multipart` ile ayrıştırılır ve `Request.MultipartForm` üzerinde önbelleğe alınır; tüm gövde sınır içinde olduğu için geçici dosya oluşmaz.
- `http.Context.FormFile`/`FormFiles` yüklenen dosyaları `*http.File` olarak döndürür; multipart olmayan isteklerde dosya yokmuş gibi davranır.
- `http.File` `Open`, `Bytes(limit)`, `DetectContentType` ve `Save(dir)` sunar. `Filename` dizin ve kontrol karakterlerinden arındırılır; `Save` hedef dizini oluşturur ve mevcut dosyanın üzerine yazmaz.
- `DetectContentType` bildirilen tür genel ise ilk 512 baytı koklar; güvenlik için `text/html` sonucu `application/octet-stream`'e düşürülür.
- Dosya türü, boyutu ve içeriği uygulama tarafından doğrulanmalıdır; framework yalnızca yol kaçışını ve çerez/limit sınırlarını engeller.
- Varsayılan gövde sınırı 10 MiB değerindedir; `BindFormLimit` ile istek başına daraltılır. Content-Length değerine güvenilmez, sınır okuma sırasında da uygulanır.
- Başarılı bağlamadan sonra `Validate` varsa çalıştırılır. `BindForm`, oturum middleware gövdeyi önceden ayrıştırmışsa `Request.PostForm` değerlerini yeniden kullanır.
- Form binding bir kimlik doğrulama veya yetkilendirme katmanı değildir; uçlar ayrıca `auth`, `session` veya policy middleware ile korunmalıdır.
- `http.Context.BindQuery`, aynı `form` etiketleriyle URL query string'ini bağlar; gövdeyi okumaz ve `Validate` çalıştırır. Üretilen `BindForm` metodu yeniden kullanılır.

### 4.5 Veritabanı ve Migration

Bağlantı yöneticisi `database/sql` üzerine incedir; sürücü uygulama tarafından import edilir:

```go
db, err := database.Open("sqlite", "file:app.db", database.Question{})
if err != nil {
	return err
}
defer db.Close()
```

- `Open` ve `Wrap` bir `*DB` döndürür; `DB.Std()` her zaman kaçış kapısıdır.
- `DB` ve `Tx`, `Executor` arayüzünü karşılar. Repository sözleşmeleri `context.Context` ve `database.Executor` alır; aynı repository hem transaction içinde hem dışında çalışır.
- Sorgular `?` placeholder'ıyla yazılır; `DB` ve `Tx` her çağrıda dialect'e göre rebind eder. `Question` SQLite, `Dollar` PostgreSQL, `Backtick` MySQL ve `Bracket` SQL Server içindir; `Quote` tanımlayıcıları dialect'e göre kaçırır.
- `DB.Transaction`, fonksiyon hatasında veya panic'te rollback, başarıda commit eder.

Query builder:

```go
query, args, err := database.Select("id", "name").
	From("users").
	WhereEq("id", 42).
	Build()
```

- `Build` saftır: SQL metni ve argüman sırası üretir, veritabanına dokunmaz.
- `Select`, `Insert`, `Update` ve `Delete` builder'ları aynı `Builder` arayüzünü uygular.
- `Select` ayrıca `Join`/`LeftJoin`/`RightJoin`/`FullJoin`, `Distinct`, `With` (CTE), `Union`/`UnionAll`, `GroupBy`, parametreli `Having` ve `ForUpdate`/`ForShare` destekler; tablo ve sütun adları katı tanımlayıcı kuralıyla doğrulanır. `SelectRaw`/`RawColumns` sabit ifadeler için doğrulamasız kaçış kapısıdır.
- `Update` ve `Delete` en az bir koşul ister; tüm satırlar için açıkça `.All()` çağrılır.
- `Select` koşul yardımcıları `WhereEq`, `WhereNe`, `WhereGt`/`WhereGte`/`WhereLt`/`WhereLte`, `WhereIn`/`WhereNotIn`, `WhereBetween`/`WhereNotBetween`, `WhereNull`/`WhereNotNull`, `WhereLike`/`WhereNotLike` ve `WhereContains` sunar. `WhereContains` LIKE jokerlerini (`%`, `_`, `!`) `ESCAPE '!'` ile kaçırır.
- `Insert` çoklu satır, `OnConflict(...).DoUpdate(...)`/`DoNothing()` (PostgreSQL/SQLite) ve `OnDuplicateKey(...)` (MySQL) ile upsert destekler; `Returning(...)` PostgreSQL/SQLite'ta etkilenen satırları döndürür.
- `Update` `Increment`/`Decrement` ve `Returning`; `Delete` `Returning` sunar. `database.Expr` güvenilir sabit ham ifadeler içindir.
- `database.Page`/`NewPage` 1-tabanlı sayfalamayı normalize eder (varsayılan boyut 20, üst sınır 100); `SelectBuilder.Paginate` buna göre `LIMIT`/`OFFSET` uygular.
- Boş tablo/kolon, boş koşul, argüman sayısı uyuşmazlığı ve negatif limit `Build` hatasıdır.

Satır tarama:

```go
var users []User
err := database.All(ctx, db, &users, "SELECT id, name FROM users WHERE active = ?", true)
```

- `Get` tek satırı, `All` tüm satırları tarar. Kolonlar önce `db`, sonra `json` etiketi, sonra alan adıyla büyük/küçük harf duyarsız eşlenir; gömülü struct'lar düzleştirilir, bilinmeyen kolonlar atlanır, NULL pointer alanları `nil` bırakır.
- Tarama `reflect` kullanır; framework'ün DI/route/validation yolundaki "runtime reflection yok" kuralı bu yardımcı için geçerli değildir. Sıcak yollarda generated `Scan` tercih edilebilir.

Migration'lar Go fonksiyonlarıdır:

```go
//bracket:migration 20241203000000_create_users
func CreateUsers(ctx context.Context, tx *database.Tx) error {
	_, err := tx.Exec(ctx, "CREATE TABLE users (id INTEGER PRIMARY KEY)")
	return err
}
```

- Yönerge yalnızca paket düzeyindeki bir fonksiyonun doc yorumunda bulunur; imza `func(context.Context, *database.Tx) error` olmalıdır.
- Ad harf, rakam, `_`, `.` ve `-` içerebilir; boşluk içeremez ve benzersizdir.
- `bracket generate`, migration'ları ada göre sıralayıp `migrations_gen.go` içindeki `Migrations` değişkenine kaydeder. `Migrations` adı rezervedir; runtime'da dosya sistemi taranmaz.
- `database.NewMigrator(db).Up(ctx, Migrations)` yalnızca bekleyenleri uygular ve uygulanan adları döndürür; ikinci çağrı boş liste döner.
- Uygulanan sürümler `schema_migrations(version, applied_at)` tablosunda tutulur. Her migration kendi transaction'ındadır; hata veya panic kaydı ve değişiklikleri birlikte geri alır.
- Bekleyen bir migration, uygulanmış en yüksek sürümden küçükse runner hata döner; liste her zaman artan sırada olmalıdır.

### 4.6 Console ve Scheduler

Hedef: komutları ve zamanlanmış görevleri yalnızca derleme zamanında keşfetmek; çalışma zamanında reflection veya dosya taraması yapmamak.

Console:

```go
//bracket:command greet
func Greet(ctx context.Context, args []string) error {
	fmt.Fprintln(os.Stdout, "merhaba", strings.Join(args, " "))
	return nil
}
```

- Düz komut yalnızca paket düzeyindeki bir fonksiyonun doc yorumunda bulunur; imza tam olarak `func(context.Context, []string) error` olmalıdır.
- Container komutu `//bracket:command NAME -> @Controller.Method` biçimindedir; metot `func(context.Context, []string) error` imzasına sahip olmalıdır ve `@Controller` container'da `//bracket:provide` veya `//bracket:inject` ile bulunmalıdır.
- Ad harf, rakam, `_`, `.`, `-` ve `:` içerebilir; boşluk içeremez ve benzersizdir.
- `bracket generate` komutları ada göre sıralar; tümü düz komutsa `commands_gen.go` içindeki `Commands` değişkenini, en az bir container komutu varsa `CommandsWith(container *Container) []console.Command` fonksiyonunu üretir. `Commands` ve `CommandsWith` adları rezervedir.
- `console.Command` arayüzü `Name() string` ve `Run(context.Context, []string) error` metotlarını taşır. `console.New` düz bir fonksiyonu komuta uyarlar; `console.Run(ctx, Commands, args)` ada göre komutu çalıştırır. Bilinmeyen komut `console.UnknownCommandError` döndürür; argüman yoksa `console.ErrNoCommand` döner.
- Komut gövdesi uygulama kodudur; çıktı ve hata yönetimi komuta aittir.

Scheduler:

```go
//bracket:schedule cleanup */5 * * * *
func Cleanup(ctx context.Context) error {
	return store.PurgeExpired(ctx)
}
```

- Yönerge adı ve beş alanlı cron ifadesini taşır; imza tam olarak `func(context.Context) error` olmalıdır. Container görevi `... -> @Controller.Method` ile yazılır; metot aynı imzaya sahip olmalı ve `@Controller` container'da `//bracket:provide` veya `//bracket:inject` ile bulunmalıdır.
- Cron alanları dakika, saat, ayın günü, ay ve haftanın günüdür. `*`, tek değer, liste, aralık ve `/adım` desteklenir. Haftanın günü `0` veya `7` pazar, `1` pazartesidir. Ay ve gün adları desteklenmez.
- Ayın günü ile haftanın günü ikisi de kısıtlıysa standart cron gibi OR uygulanır; aksi halde kısıtlı alan AND gibi davranır.
- `bracket generate` görevleri ada göre sıralar; tümü düzse `schedules_gen.go` içindeki `Schedules` değişkenini, en az bir container görevi varsa `SchedulesWith(container)` fonksiyonunu üretir. `Schedules` ve `SchedulesWith` adları rezervedir. `scheduler.New(Schedules...)` ifadeleri ve imzaları yeniden doğrular.
- `scheduler.Schedule` ayrıştırılmış cron ifadesidir; `Parse`, `Matches` ve `Next` sunar. `Next` verilen zamandan sonraki ilk dakikayı bulur; on yıl içinde eşleşme yoksa `false` döner.
- `Scheduler.Run(ctx)` dakika sınırlarında bekleyen görevleri eşzamanlı çalıştırır. `RunOnce(ctx, now)` test ve elle çalıştırma içindir; oluşan hataları döndürür. `WithErrorHandler` ile `Run` sırasındaki görev hataları raporlanır; varsayılan olarak sessizce yutulur. Panic, `scheduler: task ... panicked` hatasına çevrilir ve döngü durmaz.
- Hiçbir adımda üçüncü taraf cron kütüphanesi kullanılmaz.


### 4.7 Auth ve Session

Politikalar yalnızca paket düzeyindeki bir fonksiyonun doc yorumunda işaretlenir:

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

- İmza tam olarak `func(context.Context, *auth.User) error` olmalıdır. Metot, generic, variadic, gövdesiz fonksiyon ve tip takma adı dışındaki uyumsuz imzalar reddedilir.
- Ad harf, rakam, `_`, `.`, `-` ve `:` içerebilir; boşluk içeremez ve benzersizdir. Aynı fonksiyona ikinci politika yönergesi yazılamaz.
- `Policies` ve `CheckPolicy` adları rezervedir. `bracket generate` politikaları ada göre sıralayıp `policies_gen.go` içindeki `Policies` listesine ve `CheckPolicy` yardımcısına yazar.
- `CheckPolicy(ctx, user, name)` bilinmeyen politikada `*auth.UnknownPolicyError` döndürür; hata mevcut adları içerir. Politika hatası HTTP'ye çevrilecekse `auth.ErrUnauthenticated` veya `auth.ErrForbidden` döndürülmelidir.
- Üretilen `Policies` listesi boşsa dosya üretilmez.

Şifre hashleme:

```go
hash, err := auth.Hash("parola")
ok, err := auth.Verify("parola", hash)
```

`Hash` ve `Verify` varsayılan `Hasher` ile çalışır; özel parametreler için `auth.DefaultHasher()` veya `(&auth.Hasher{Iterations: ...}).Hash` kullanılır. `Hash` her çağrıda rastgele tuz üretir; `Verify` sabit zamanlı karşılaştırma yapar ve yanlış parolada `false, nil` döner.

Session:

```go
store := session.NewSQLStore(db)
if err := store.Ensure(ctx); err != nil {
	return err
}
manager := session.New(store,
	session.WithCookieName("bracket_session"),
	session.WithTTL(2*time.Hour),
	session.WithSecure(true),
	session.WithSameSite(http.SameSiteLaxMode),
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

- `Manager.Load` çerezde geçerli ve store'da bulunan kimliği yükler. Bilinmeyen, süresi geçmiş veya biçimsiz kimlik yeni oturum üretir; istemcinin seçtiği kimlik benimsenmez.
- `Middleware`, yeni oturumun çerezini handler yanıt yazmadan önce ayarlar; handler sonunda yalnızca değişen veriyi store'a yazar. Mevcut oturum çerezini her istekte yenilemez.
- `Regenerate` yeni kimlik üretir, veriyi yeni kimliğe taşır ve eskiyi siler. Kimlik doğrulamasından sonra çağrılmalıdır. `Destroy` veriyi siler ve çerezi sona erdirir; her iki metot da yanıt yazılmadan önce çağrılmalıdır, aksi halde tarayıcı başlığı görmez.
- Bellek store'u veriyi JSON üzerinden kopyalar. Veri yalnızca JSON uyumlu değerler içermelidir; sayılar yüklemede `float64` olur. `SQLStore` bitiş zamanını Unix saniye olarak `BIGINT` sütununda tutar.
- `MemoryStore` üretim için kalıcı değildir. `SQLStore` tablo adını sabit tutar; tablo adı annotation veya kullanıcı girdisinden gelmez.

### 4.8 Görünüm

Görünümler Go kaynaklarındaki yorumlardan keşfedilir:

```go
//bracket:view home
//bracket:view users/show
```

Dizin sözleşmesi:

```
views/
  layout.html
  home.html
  users/show.html
  partials/
    footer.html
```

- Her `//bracket:view NAME` bildirimi için `views/NAME.html` dosyası bulunmalıdır; eksik dosya kaynak konumuyla üretim hatasıdır. Aynı ad iki kez tanımlanamaz.
- `NAME` harf, rakam, `_`, `.`, `-`, `:` ve `/` içerebilir. Boş segment, `.`/`..` segmenti, baş/son `/`, `.html` soneki, `partials/` öneki ve `layout` rezerve adı reddedilir.
- `views/layout.html` zorunludur. Layout, sayfa gövdesini `{{template "content" .}}` ile basar.
- `views/partials/` altındaki her `.html` dosyası özyinelemeli taranır. Partial şablon adı, `views/` sonrası yolun `.html` olmadan hâlidir; örneğin `views/partials/footer.html` için `{{template "partials/footer" .}}`.
- Sayfa dosyası düz gövdedir; `{{define "content"}}` yazılmaz. Sayfa, layout ve partial'larla birlikte `NewViews` içinde bir kez derlenir.
- `bracket generate`, şablonları çalışma zamanında aramaz. Üretilen dosya `//go:embed all:views` ile bütün dizini binary'ye gömer.
- Özel şablon fonksiyonları için `NewViewsWith(view.WithFuncs(...))` kullanılır; `NewViews()` opciyonsuz sarmalayıcıdır. Üretim, bilinmeyen fonksiyonları çözemediği için özel fonksiyonlu şablonların sözdizimi hatası ilk çağrıda döner.
- `html/template` otomatik kaçışı kapatılmaz. Kullanıcı verisi `template.HTML` gibi bir türe elle dönüştürülmedikçe kaçışlanır.
- `Engine.Render` önce tampona yazar. Şablon yürütme hatasında yanıt durumu ve gövdesi değişmez; başarıda `Content-Type` ve durum kodu yazılır.
- `NewViews` ve `NewViewsWith` adları rezervedir. Aynı pakette kullanıcı tanımlıysa üretim hata verir. Üretim çıktısı `views_gen.go` adını taşır ve bu ad rezervedir.

### 4.9 Event

Event'ler ve listener'lar yalnızca doc yorumlarında işaretlenir:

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

- `//bracket:event NAME` bildirimi bir tipin doc yorumuna yazılır. Tip aynı pakette tanımlı, struct, generic olmayan ve alias olmayan bir tip olmalıdır. EVENT adı paket içinde tekil, boşluk içermeyen ve en fazla 255 bayttır; harf, rakam, `_`, `-`, `.` ve `:` kullanabilir.
- `//bracket:listener EVENT` bildirimi paket düzeyi bir fonksiyonun doc yorumuna yazılır. Fonksiyon gövdesi olmalı ve tam olarak `func(context.Context, *EVENT_TİPİ) error` imzasını taşımalıdır. Container listener `... -> @Controller.Method` ile yazılır; metot aynı imzaya sahip olmalı ve `@Controller` container'da bulunmalıdır. Variadic, generic fonksiyon ve yanlış payload tipi reddedilir.
- Listener'ın bildirdiği event daha önce `//bracket:event` ile tanımlanmış olmalıdır. Bilinmeyen event, yinelenen event adı, aynı tipe iki event yönergesi ve aynı fonksiyona iki listener yönergesi üretim hatasıdır.
- `Events`, `NewEvents` ve `NewEventsWith` adları rezervedir. Üretilen dosyanın import adları (`context`, `fmt`, `event`) ile çakışan paket düzeyi tip veya fonksiyon adları da reddedilir.

Üretilen `events_gen.go` sözleşmesi:

```go
type Events struct {
	*event.Dispatcher
}

func NewEvents() (*Events, error)
func (events *Events) DispatchUserRegistered(ctx context.Context, payload *UserRegistered) error
func (events *Events) Dispatch(ctx context.Context, payload any) error
```

- `NewEvents` her bildirimi `dispatcher.Declare` ile kaydeder, listener'ları kaynak sırasıyla `dispatcher.Register` ve `event.Typed` ile bağlar. Hiç event yoksa dosya üretilmez ve eski çıktı silinir.
- `Dispatch<Tip>` nil alıcı veya nil payload'da `event.ErrNilDispatcher` / `*event.NilEventError` döner. `Dispatch`, payload'ın dinamik tipine göre bir switch yapar; tanınmayan tip `*event.UnknownEventError` üretir.
- Listener'lar kayıt sırasıyla çalışır. İlk hata akışı durdurur ve `*event.ListenerError` içinde döner; panic `*event.PanicError` olur. Bir dispatch sırasında yapılan yeni kayıt o dispatch'i etkilemez, sonraki dispatch'te görünür.
- Dispatcher eşzamanlı dispatch için güvenlidir. Handler'lar kendi paylaşımlı verilerini kendileri korumalıdır.

## 5. İstek Yaşam Döngüsü

```
net/http
  └─ Kernel.ServeHTTP
       ├─ ResponseWriter sarmalama
       ├─ panic recovery (defer)
       ├─ global middleware zinciri
       │    └─ dispatch
       │         ├─ route match
       │         ├─ 404 / 405
       │         ├─ route.Handler
       │         └─ handler hatası → ErrorHandler
       └─ middleware hatası → ErrorHandler
```

Handler hataları mümkün olduğunca middleware zinciri içinde, yanıt yazılmadan önce çözülür. Böylece logger gibi middleware'ler son durum kodunu görür. Yanıt başladıktan sonra oluşan hatalar istemciye sızdırılmaz; günlüğe yazılır.

Varsayılan hata gövdesi:

```json
{"error":{"status":404,"message":"Not Found"}}
```

Yapılandırılmış doğrulama hataları `422` ve `fields` haritası ekler:

```json
{"error":{"status":422,"message":"validation failed","fields":{"name":"must be at least 2 characters"}}}
```

Bilinmeyen hatalar `500` olur ve ayrıntıları istemciye gönderilmez. İç hata zinciri `slog` ile kaydedilir.

İsteğe bağlı RFC 9457 problem details:

```go
kernel.SetErrorHandler(http.ProblemHandler)
return http.NewProblem(http.StatusForbidden, "Forbidden", "no access").
	WithExtension("code", "media_locked")
```

- `Problem` alanları `type`, `title`, `status`, `detail` ve `instance`; `WithExtension` ek üyeler ekler. `WithError` yalnızca hata zinciri/log içindir.
- `ProblemHandler` `application/problem+json` yazar. Doğrulama hataları `errors` üyesinde alan→mesaj haritası olarak yer alır.
- 5xx yanıtlarında iç hata ayrıntısı istemciye taşınmaz; varsayılan `{"error": ...}` gövdesi değişmez.
- `HTMLErrorHandler`, sunucu tarafında render edilen uygulamalar için kaçışlanmış bir HTML hata sayfası ve doğrulama listesi üretir.

## 6. Dosya ve İsimlendirme Kuralları

- Paket adları kısa, tekil ve küçük harftir.
- Bir dosya yalnızca birincil bir kavramı işler; test dosyası aynı kavramı doğrular.
- Genel API'de kısaltma yerine açık isim tercih edilir (`NewResponseWriter`, `DefaultErrorHandler`).
- Üretilen dosyalar `// Code generated ... DO NOT EDIT.` başlığı taşır ve elle düzenlenmez.
- Yeni bir modül eklenirken önce `DESIGN.md` içinde sözleşmesi yazılır, sonra testleri, sonra uygulaması gelir.

## 7. Yol Haritası

### v1.4.0 — Tam SQL desteği ve CSRF düzeltmesi (tamamlandı)

- SQL builder'ları: `DISTINCT`, CTE (`With`), `UNION`/`UNION ALL`, `RIGHT`/`FULL JOIN`, `BETWEEN`/`LIKE`/`NOT IN`, `FOR UPDATE`/`FOR SHARE`, upsert (`OnConflict`/`OnDuplicateKey`), `Returning` ve `Expr`.
- Dialect'ler: `Backtick` (MySQL) ve `Bracket` (SQL Server); güvenli tanımlayıcı kaçışı.
- `Get`/`All` satır tarama; `db`/`json` etiketleri, gömülü struct, pointer ve `sql.Scanner` alanları.
- SQL store'larında transaction uyumlu constructor'lar, `Purge`/`Len`/`Reset`.
- `CSRFConfig.Except` muafiyeti router ile aynı kanonik yolu kullanır; dot-segment kaçışı kapatıldı.

### v1.3.0 — Çoklu dosya akışı ve container schedule/policy (tamamlandı)

- `http.Context.FormFilesStream` ile çoklu dosya yüklemeleri forma çözümlenmeden akıtılır.
- `//bracket:schedule NAME CRON -> @Controller.Method` ve `//bracket:policy NAME -> @Controller.Method` container biçimleri; `SchedulesWith`, `PoliciesWith` ve `CheckPolicyWith` üretimi.
- Örnek uygulama ve tüm dillerde statik dokümantasyon güncellendi.

### v1.2.0 — Container komutları ve akışlı yükleme (tamamlandı)

- `//bracket:command NAME -> @Controller.Method` ile container tabanlı console komutları; pakette container komutu varsa `CommandsWith(container)` üretilir.
- `http.Context.FormFileStream` ile multipart yüklemeler forma çözümlenmeden bir `io.Writer`'a akıtılır.
- `http.ErrNilWriter` sentinel hatası.

### v1.1.1 — Sürüm sabiti düzeltmesi (tamamlandı)

- `bracket.Version` ve dokümantasyon sürüm etiketleri yayınlanan sürümle eşitlendi.
- `v1.0.0` ve `v1.1.0` etiketleri geriye dönük olarak sabit tutulur.

### v1.1.0 — Container tabanlı handler'lar ve çok dilli dokümantasyon (tamamlandı)

- `@Controller.Method` route sözdizimi ve `RegisterRoutesWith(router, container)` ile container tabanlı handler çözümü.
- `http.HTMLErrorHandler`, `CSRFConfig.Except` ve doğrulama hata anahtarlarında `form` fallback'i.
- Etkileşimli `bracket new` şablonları (`minimal`, `api`, `web`) ve yayınlanmış modül için `go mod download` adımı.
- Statik dokümantasyona dil seçici ve tüm dillerde aynı sidebar/bölüm yapısı.
- Ek HTTP durum sabitleri.

### v1.0.0 — İlk kamuya açık sürüm (tamamlandı)

- Modül yolu `github.com/Toolifya/bracket`; MIT lisansı, katkı/güvenlik/davranış belgeleri, CI, Pages ve Dependabot.
- HTTP çekirdeği, derleme zamanı route/URL/container/config/doğrulama/form/migration/komut/görev/politika/görünüm/event üretimi.
- Auth/session, SQL builder ve migration, cache/storage, queue/mail/event/scheduler, SSE/WebSocket, imzalı URL'ler, imaging, metrics/tracing ve CLI.
- Güvenilir proxy desteğiyle `middleware.ClientIP` / `ClientIPConfig`; IPv4/IPv6/port normalizasyonu, özel forwarding başlığı ve `ClientIPFrom`.
- `ClientIPKey` çözülen istemci adresini otomatik kullanır; `RateLimiter` ters proxy arkasında doğru anahtarla çalışır.
- README dosyaları yedi dile ayrıldı; güvenlik/davranış belgelerindeki kişisel iletişim bilgileri kaldırıldı.
- İlk kamu sürümü öncesi iç kilometre taşları aşağıda kronolojik olarak korunur; bu numaralar yayınlanmış bağımsız sürümler değildir.

### v0.2 — Container ve Config (tamamlandı)

Hedef: runtime reflection'sız bağımlılık çözümü ve ortam değişkenlerinden tipli config.

Gerçekleşen akış:

```go
//bracket:provide
func NewUserRepository(db *sql.DB) *UserRepository

//bracket:inject
type UserService struct {
	Repo *UserRepository
}
```

```go
//bracket:config
type Config struct {
	DSN string `env:"DATABASE_URL" required:"true"`
}
```

`bracket generate`, `container_gen.go` içinde şunları üretir:

```go
type Container struct { ... }

func NewContainer() (*Container, error) {
	// bağımlılıklar topolojik sırayla kurulur
}
```

- Grafik döngüsü, eksik sağlayıcı ve yinelenen sağlayıcı üretim zamanında kaynak konumuyla raporlanır.
- Lifetime singleton'dır; request-scoped lifetime ileride ayrı bir üretim geçişiyle eklenecek.
- Service locator üretilmez; tüketiciler alanlarını normal Go ile alır.
- Config şeması desteklenen scalar tipler, `env`, `default` ve `required` etiketleriyle üretim zamanında doğrulanır.
- `-check` modu hem `routes_gen.go` hem `container_gen.go` için bayatlık denetler.

### v0.3 — Doğrulama ve Binding (tamamlandı)

Struct etiketleri + codegen:

```go
type CreateUser struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}
```

`bracket generate`, `validate_gen.go` içinde `Validate() error` üretir. Runtime reflection ve etiket ayrıştırma yoktur; koşullar, hata mesajları ve alan yolları derleme zamanında sabitlenir. `http.Context.BindJSON` katı JSON çözümüyle doğrulamayı birleştirir; `validation.Errors` varsayılan hata işleyicisinde `422` ve `fields` gövdesine dönüşür.

### v0.4 — Veritabanı ve Migration (tamamlandı)

Hedef: `database/sql` üzerine ince bağlantı yönetimi, saf SQL builder'ları ve derleme zamanında kaydedilen migration'lar.

Gerçekleşen:

- `database.Open`/`Wrap` ile `DB` ve `Tx`; her sorgu dialect'e göre rebind edilir ve context taşır.
- `Select`, `Insert`, `Update` ve `Delete` builder'ları yalnızca SQL ile argüman üretir; testler bunları saf fonksiyon gibi doğrular.
- `//bracket:migration` doc yorumları `bracket generate` ile `migrations_gen.go` içindeki sıralı `Migrations` listesine bağlanır.
- `database.Migrator`, `schema_migrations` tablosu üzerinde ileri yönlü çalışır; her migration tek transaction'dır ve kayıt ile değişiklik birlikte commit/rollback edilir.
- `-check` modu migration dosyasının bayatlığını da denetler.

### v0.5 — Console ve Scheduler (tamamlandı)

Gerçekleşen:

- `console.Command` arayüzü.
- Komutlar `//bracket:command` ile kaydedilir; üretilen `Commands` registry'si uygulamaya bağlanır.
- Scheduler, cron ifadelerini stdlib ile ayrıştırır; görev listesi üretilen koddan gelir.

### v0.6 — Auth ve Session (tamamlandı)

Gerçekleşen:

- `github.com/Toolifya/bracket/auth`: PBKDF2-HMAC-SHA256 parola hash/verify (`ErrInvalidHash`, `ErrInvalidHashParams`), `User`, `Policy`, `Check`, `Authorize`, `ErrUnauthenticated`/`ErrForbidden`.
- `//bracket:policy NAME` taraması, imza doğrulaması, rezerve ad denetimi ve `policies_gen.go` üretimi. `Policies` ve `CheckPolicy` rezervedir; bilinmeyen ad `*auth.UnknownPolicyError`.
- `github.com/Toolifya/bracket/session`: `Store`, `MemoryStore`, `SQLStore` (sabit `sessions` tablosu, `Ensure`), `Manager`, cookie middleware, `Session` API'si (`ID/Get/String/Set/Delete/Clear/Data/Changed/Save/Regenerate/Destroy`).
- 32 bayt rastgele kimlik, raw URL-safe base64 çerez, `HttpOnly`, varsayılan `SameSite=Lax` ve 2 saat TTL. Bilinmeyen/geçersiz çerez yeni oturum üretir; `Regenerate` kimlik sabitlemesine karşı rotasyon sağlar.
- Örnek uygulamada `admin` politikası ve `CheckPolicy`; auth/session testleri geçici paketler ve fake SQL driver'ıyla çalışır.

### v0.7 — Görünüm (tamamlandı)

Gerçekleşen:

- `github.com/Toolifya/bracket/view`: `File`/`Spec` ile açık şablon listesi, `New`, `Render`, `RenderWriter`, `Names`, `Has` ve `WithFuncs`.
- Her sayfa layout ve partial'larla önceden derlenir; render tampona yazılır, hata yarım yanıt bırakmaz. `html/template` otomatik kaçışı açıktır.
- `//bracket:view NAME`, sabit `views/NAME.html` sözleşmesi, zorunlu `views/layout.html` ve `views/partials/**/*.html` keşfi.
- `views_gen.go` içinde `//go:embed all:views`, `NewViews` ve açık `view.Spec` üretimi. Şablonlar binary'ye gömülür; runtime dizin taraması yok.
- `ErrInvalidSpec`, `*UnknownViewError`, `*TemplateError` ve `*RenderError` hata sözleşmeleri; örnek uygulamada layout, partial ve HTML ana sayfa.

### v0.8 — Event, Queue, Cache, Mail, Storage (tamamlandı)

Beş modül de stdlib üzerine kuruludur; hiçbiri runtime reflection veya üçüncü taraf bağımlılık kullanmaz. Event keşfi derleme zamanında yapılır; queue, cache, storage ve mail sürücüleri açık arayüzlerle uygulamaya bağlanır.

#### Event

- §//bracket:event NAME§ ve §//bracket:listener EVENT§ söz dizimi §4.9§'da tanımlıdır. §internal/event§ yalnızca tarama, imza doğrulaması, rezerve ad denetimi ve §events_gen.go§ üretimi yapar.
- Runtime `github.com/Toolifya/bracket/event` paketi adlandırılmış listener kaydı, sıralı yürütme, ilk hatada durma ve panic sarma sağlar. `Events` / `NewEvents` rezervedir; üretilen tip `*event.Dispatcher` gömer.
- Dispatcher eşzamanlı dispatch için güvenlidir. Dispatch sırasında yapılan kayıt o dispatch'in anlık görüntüsünü değiştirmez. Bilinmeyen event, nil payload, listener hatası ve panic tipli hata değerleriyle raporlanır.

#### Queue

- `queue.Queue` sözleşmesi `Push`, `Reserve`, `Delete`, `Release`, `Size` ve `Clear` metotlarından oluşur. İş adı boş olamaz, 255 baytı aşamaz ve yalnızca harf, rakam, `_`, `-`, `.`, `:` içerebilir. Boş ad `ErrEmptyName`, geçersiz ad `ErrInvalidName`, geçersiz iş kimliği `ErrInvalidJobID` döner.
- `queue.File` işleri kök altında `pending/` ve `reserved/` dizinlerinde `<id>.json` dosyalarıyla saklar. `Reserve`, işi önce `os.Rename` ile `reserved/` altına taşıyarak atomik sahiplenir; deneme sayacını artırır. Geçici `.tmp` dosyaları iş sayılmaz.
- `queue.SQL` sabit `queue_jobs(id, name, payload, attempts, available_at, created_at, reserved)` tablosunu kullanır. `Ensure` tabloyu oluşturur. `Reserve`, transaction içinde koşullu `UPDATE ... WHERE id = ? AND reserved = 0` ile sahiplenir; başka bir worker işi aldıysa yeniden dener. Payload `TEXT` sütununda base64'tür.
- `Push` ve `Release` negatif gecikmeyi sıfır kabul eder. Sıfır gecikme işi hemen hazır yapar. Hazır iş yoksa `Reserve` `ErrEmpty`, bulunmayan iş `ErrNotFound` döner.
- `queue.Worker` handler'ları açıkça `map[string]Handler` ile alır; reflection veya otomatik keşif yoktur. Başarılı iş silinir. Handler hatası `MaxAttempts` dolmadıkça `RetryDelay` ile yeniden kuyruğa alınır; varsayılan `MaxAttempts` 3'tür. Bilinmeyen handler hemen silinir. Panic `*PanicError`, bilinmeyen ad `*UnknownJobError` olur. `Work`, hazır iş kalmayınca nil döner ve `OnError` ile hataları raporlar.
- `ErrNilQueue` ve `ErrNilContext` ortak sözleşmedir. `File` yol doğrulamasını iş kimliği üzerinden yapar; kullanıcı girdisi dosya adına doğrudan akmaz.

#### Cache

- `cache.Store` `Get`, `Set`, `Delete`, `Clear` sunar. `ttl <= 0` süresizdir. Anahtar boş olamaz ve 255 baytı aşamaz; `ErrEmptyKey`, `ErrKeyTooLong`, `ErrNilStore`, `ErrNilContext`.
- `MemoryStore` eşzamanlıdır; değerleri kopyalar ve süresi geçenleri tembel siler. `GetJSON[T]` / `SetJSON[T]` yalnızca `encoding/json` kullanır; sayılar yüklemede `float64` olur.
- `SQLStore` sabit `cache(key, value, expires_at)` tablosunu kullanır; `Ensure` oluşturur. Değer `TEXT` sütununda base64, son kullanma Unix saniye `BIGINT` olarak tutulur. Boş `expires_at` süresiz anlamına gelir.
- `Loader` ve `GetOrLoad[T]` tek uçuşlu doldurma sağlar: eşzamanlı ıskalamalar tek `load` çağrısını paylaşır, hatalar cache'lenmez ve cache yazma hatası isteği düşürmez. Aynı anahtar farklı `T` ile yüklenirse `ErrLoaderTypeMismatch` döner.
- `PrefixStore` ve `DeletePrefix` önekle toplu silme sağlar. `MemoryStore` ve `SQLStore` uygular; SQL'de LIKE jokerleri kaçırılır. Boş önek `ErrEmptyKey`, desteklemeyen store `ErrUnsupported` döner.

#### Mail

- `mail.Message` `From`, `To`, `Cc`, `Bcc`, `Subject`, `Text`, `HTML`, `Headers` alanlarını taşır. `Build` RFC 5322 başlıkları, tarih, `MIME-Version`, quoted-printable gövde ve gerekirse `multipart/alternative` üretir.
- `From` ve her alıcı `net/mail.ParseAddress` ile doğrulanır. `Bcc` yalnızca SMTP zarfına girer, başlıklara yazılmaz. `From`, `To`, `Cc`, `Bcc`, `Subject`, `Date`, `MIME-Version`, `Content-Type` ve `Content-Transfer-Encoding` rezerve başlıklardır. CR/LF enjeksiyonu `ErrInvalidHeader` / `ErrInvalidAddress` ile reddedilir.
- `MemoryMailer` doğrulanmış mesajı derin kopyalayarak kaydeder; `Messages` ve `Clear` testler içindir.
- `SMTPMailer` `net.Dialer.DialContext`, opsiyonel STARTTLS, opsiyonel `smtp.Auth`, `MAIL`, `RCPT`, `DATA`, `QUIT` akışını izler. `WithSMTPTLS` verilmezse TLS başlatılmaz; verilirse `ServerName` boşsa `Host` kullanılır. Bağlantı ve komutlar context ve timeout taşır.

#### Storage

- `storage.Disk` `Get`, `Put`, `Delete`, `Exists`, `List`, `Open` sunar. `NewLocal(dir)` dizini oluşturur/açar ve `os.Root` kullanır.
- Yollar göreli ve `/` ayırıcılıdır. Mutlak yol, `..`, ters eğik çizgi, NUL ve kök dışına çıkan sembolik bağlantılar `ErrInvalidPath` ile reddedilir. `Put` üst dizinleri oluşturur; `Delete` olmayan dosyayı hata saymaz; `Open` dosyayı çağıranın kapatması için döndürür.
- `List`, öneke göre sıralı yol listesi döndürür. `FS()`, diski salt okunur `io/fs` görünümüyle sunar. `ErrNilDisk` ve `ErrNilContext` ortak hata sözleşmesidir.
- `Statter` (`Stat`) ve `Seeker` (`OpenSeeker`) opsiyonel arayüzlerdir; `Local` ikisini de uygular. `OpenSeeker` `io.ReadSeekCloser` döndürür ve `http.Context.SendContent` ile Range/seek destekli medya servisi sağlar. `Disk` arayüzü değişmez.

#### Testler

- Event generator testleri tip/fonksiyon konumu, imza doğrulaması, alias/generic/rezerve ad/import çakışması ve deterministik çıktıyı kapsar.
- Queue testleri dosya sürücüsünde round-trip, gecikme, atomik eşzamanlı sahiplenme, bozuk dosya ve doğrulamayı; SQL sürücüsünde fake driver ile claim/serbest bırakma/silme/clear ve bozuk payload'ı kapsar. Worker testleri başarı, yeniden deneme, deneme sınırı, bilinmeyen handler, panic ve gecikmeli retry'ı kapsar.
- Cache, mail ve storage testleri stdlib fake/gerçek dosya sistemiyle çalışır; üçüncü taraf paket yoktur.


### v1.0 — API dondurma, güvenlik ve kararlılık (tamamlandı)

- Dışa açık paket API'si ve üretilen kod sözleşmeleri SemVer ile donduruldu. Major sürüm olmadan imza değişmez; kaldırmalar bir minor boyunca `Deprecated:` işaretiyle duyurulur.
- `TestGeneratedAPIBackwardCompatibility`, tüm generator'ları bir fixture üzerinde çalıştırır ve dışa açık üretilen bildirimleri `internal/codegen/testdata/generated_api.txt` anlık görüntüsüyle karşılaştırır. Rezerve adlar, typed dispatcher imzaları ve registry tipleri bu sözleşmenin parçasıdır.
- JSON binding istek gövdesi varsayılan 10 MiB ile sınırlandı. `DecodeJSONLimit` istek bazında daraltma sağlar; aşım `ErrBodyTooLarge` ve `413` üretir. `ContentLength` yalnızca erken reddetme için kullanılır; asıl sınır okuma sırasında uygulanır.
- `BindJSON` ve `DecodeJSON`, nil context/request/body durumlarını panic yerine `ErrNilContext`, `ErrNilRequest` ve `ErrNilBody` ile bildirir. `AsError` gövde aşımını istemciye ayrıntı sızdırmadan `413`'e eşler.
- `examples/hello` içindeki `POST /features` ucu cache, storage, mail, queue ve event akışını geçici kaynaklarla uçtan uca çalıştırır ve test eder.
- Router statik/parametre/catch-all eşleştirmesi, bellek cache ve event dispatcher için `testing.B` benchmark'ları eklendi. README ölçüm komutlarını ve yorumlama yöntemini belgeler.
- Güvenlik denetimi; hata ayrıntısı sızıntısı, oturum sabitleme, cookie nitelikleri, PBKDF2 parametre sınırları, yol kaçışı, mail CR/LF enjeksiyonu ve SQL tanımlayıcı doğrulamasını kapsar. v1.0'da CSRF/rate limit uygulama sorumluluğuydu; v1.1'de güvenlik middleware'leri olarak sağlandı. v1.2'de CORS origin allowlist'i ve preflight doğrulaması eklendi. HTTPS ve `http.Server` timeout'ları hâlâ dağıtım sorumluluğudur.

### v1.1 — Güvenlik ve gözlemlenebilirlik middleware'leri (tamamlandı)

#### RequestID

- `middleware.RequestID()` / `RequestIDWith(RequestIDConfig{Header: ...})` gelen `X-Request-ID` değerini 8–128 karakter ve `[A-Za-z0-9._:-]` kümesiyle doğrular; geçerliyse korur, değilse 16 rastgele bayttan base64 URL kimlik üretir.
- Kimlik `http.Context` local'ine yazılır, yanıt başlığına eklenir ve `middleware.RequestIDFrom(c)` ile okunur. `middleware.Logger`, kimliği `request_id` alanı olarak loglar.

#### SecureHeaders

- `middleware.SecureHeaders()` katı varsayılanları uygular: CSP (`default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` ve `Permissions-Policy`.
- `DefaultSecurityHeaders()` başlangıç noktasıdır. `SecureHeadersWith(config)` yalnızca boş olmayan alanları yazar; CR/LF içeren değerler sessizce atlanır. HSTS varsayılan olarak kapalıdır ve yalnızca HTTPS dağıtımında açılmalıdır.

#### CSRF

- `middleware.CSRF()` / `CSRFWith(CSRFConfig{Header, FormField, Except})`, oturuma bağlı 32 rastgele baytlık base64 token üretir. `Except` tam yol veya `/*` ile biten önek muafiyeti tanımlar (örnek: `/api/*`). Güvenli metotlarda (`GET`, `HEAD`, `OPTIONS`, `TRACE`) token'ı hazırlar ve `CSRFToken(c)` ile sunar; güvensiz metotlarda `X-CSRF-Token` başlığını veya `_csrf` form alanını sabit zamanlı karşılaştırmayla doğrular.
- Token yoksa veya eşleşmezse ayrıntı sızdırmadan `403` döner. Oturum middleware'i yoksa `ErrCSRFNoSession` ile `500` döner. Giriş sonrası `RotateCSRFToken(c)` eski token'ı geçersiz kılar.
- `CSRF`, `session.Manager.Middleware()` sonrasında çalışmalıdır. Token yalnızca HTTP başlığında veya form gövdesinde taşınmalı, URL'ye eklenmemelidir.

#### RateLimiter

- `middleware.NewRateLimiter(RateLimitConfig)` pozitif `Limit` ve `Window` ile en fazla `MaxEntries` (varsayılan 10.000) anahtar tutar. Sabit pencereli sayaçlar mutex altında güncellenir; süresi dolan girişler pencere dolunca temizlenir.
- Varsayılan anahtar `ClientIPKey`'dir. `ClientIP` middleware'i yoksa yalnızca `RemoteAddr` kullanır ve `X-Forwarded-For`'a güvenmez; `ClientIP` eklendiğinde çözülen adresi otomatik kullanır.
- Her isteğe `X-RateLimit-Limit` ve `X-RateLimit-Remaining` yazılır. Sınır aşımı `429`, `Retry-After` ve `*http.Error` üretir. Kapasite dolduğunda yeni anahtarlar reddedilir; bu tasarım bellek kullanımını sınırlar ancak dağıtık sayaç sağlamaz.
- `examples/hello`, `RequestID` ve `SecureHeaders`'ı gerçek kernel zincirinde kullanır; testte `X-Request-ID` ve `X-Content-Type-Options` doğrulanır.

### v1.2 — CORS middleware'i (tamamlandı)

- `middleware.NewCORS(CORSConfig)` en az bir kesin origin veya `AllowOriginFunc` ister; sessiz bir `*` varsayılanı yoktur. Boş yapılandırma `ErrInvalidCORS` döner.
- Statik origin'ler tam dize eşleşmesiyle çalışır. Baştaki/sondaki boşluklar kırpılır, yalnızca kök yolundaki tek `/` normalize edilir. Origin mutlak URL olmalı; scheme ve host zorunludur; userinfo, yol, sorgu, fragment, boşluk ve kontrol karakterleri reddedilir. `null` yalnızca açıkça yapılandırıldığında kabul edilir.
- `"*"` tek başına kullanılabilir. `AllowCredentials` ile birleştirilemez; statik origin listesiyle karıştırılamaz. Dinamik `AllowOriginFunc` yalnızca statik eşleşme yoksa çağrılır ve doğrulanmış origin alır.
- `AllowedMethods` varsayılan `GET, HEAD, POST`; büyük harfe normalize edilir, HTTP token doğrulamasından geçer ve yinelenenler atılır. `AllowedHeaders` ve `ExposedHeaders` HTTP token doğrulamasından geçer; yinelenenler büyük/küçük harf duyarsız atılır. Metot ve başlık listelerinde `"*"` kabul edilmez; yalnızca origin wildcard'ı desteklenir. Boş `AllowedHeaders` özel istek başlığı isteyen preflight'ı reddeder.
- Preflight yalnızca `OPTIONS` + `Access-Control-Request-Method` varsa işlenir. Origin, istenen metot ve istenen başlıklar doğrulanır; başarılıysa `204`, `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods`, yapılandırılmışsa `Access-Control-Allow-Headers`, credential ve `Max-Age` yazılır. Hata ayrıntısı sızdırılmadan `403` döner.
- `MaxAge` negatif olamaz; sıfır başlığı atlar, pozitif değer saniyeye yuvarlanır ve 24 saatle sınırlanır. Preflight yanıtına `Vary: Access-Control-Request-Method` ve `Vary: Access-Control-Request-Headers` eklenir.
- Gerçek istekte origin eşleşirse `Access-Control-Allow-Origin`, credential ve expose başlıkları yazılır; wildcard kullanılmıyorsa `Vary: Origin` eklenir. Eşleşmeyen origin engellenmez; CORS başlıkları yazılmaz ve tarayıcı politikayı uygular. CORS auth değildir.
- `Vary` değerleri virgülle ayrılmış mevcut değerler kontrol edilerek yinelenmeden eklenir. Middleware durumsuzdur ve eşzamanlı istekler için güvenlidir.
- CORS middleware'leri zincirde oturum/CSRF'den önce, güvenlik başlıkları ve istek kimliğinden sonra konumlanmalıdır.
- Sınırlar: alt alan adı/regex eşleşmesi yoktur; bunun için `AllowOriginFunc` kullanılmalıdır. Origin allowlist'i kimlik doğrulamasının yerini tutmaz.

### v1.3 — Form binding (tamamlandı)

`form` etiketi taşıyan struct tipleri için `bind_gen.go` içinde `BindForm(url.Values) error` üretilir. Runtime reflection ve etiket ayrıştırma yoktur; form adları, hedef alanlar ve dönüşüm ifadeleri derleme zamanında sabitlenir.

- `http.Context.BindForm` ve `BindFormLimit`, yalnızca `application/x-www-form-urlencoded` gövdeleri kabul eder; gövde değerleri query değerlerinden önce gelir ve limit varsayılan olarak 10 MiB'dır.
- `string`, `bool`, işaretli/işaretsiz tam sayılar, `float32`/`float64`, yerel adlandırılmış karşılıkları, pointer ve slice türleri desteklenir; struct, map, interface, array ve iç içe pointer/slice üretim hatasıdır.
- Boş/eksik sayı ve bool değerleri sıfırlanır; pointer nil olur; `bool` için büyük/küçük harf duyarsız `1`, `true`, `on`, `yes`, `0`, `false`, `off`, `no` kabul edilir; float değerlerinde `NaN` ve `Inf` reddedilir.
- Ayrıştırma hataları `validation.Errors` üretir; gövde/query hataları `400`, desteklenmeyen içerik türü `415`, limit aşımı `413`, doğrulama hatası `422` olur.

### v1.4 — Sunucu zaman aşımları ve graceful shutdown (tamamlandı)

`http.Kernel` artık güvenli varsayılan zaman aşımlarıyla `net/http.Server` kurar ve context iptalinde uçuştaki istekleri bekleyerek kapanır.

- `ServerConfig` ve `ServerWith`, sunucu zaman aşımlarını (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`) yapılandırılabilir kılar. Sıfır değer `Default*` sabitine, negatif değer zaman aşımının kapatılmasına karşılık gelir.
- `Kernel.Run`/`RunWith`, context iptalinde `Server.Shutdown` çağırır ve `SetShutdownTimeout` (varsayılan `DefaultShutdownTimeout`, 5 saniye) kadar bekler. Kapanış zaman aşımında `Server.Close` ile bağlantılar zorla kapatılır. Temiz kapanışta `nil`, aksi halde dinleme/kapatma hatası döner.
- `Kernel.Server(addr)`, `ListenAndServe` ve `NewKernel` geriye dönük uyumludur; `Server` artık `ReadTimeout`/`WriteTimeout` de doldurur.
- Kapanış testleri gerçek bir TCP dinleyicisi üzerinde uçuştaki yavaş isteğin tamamlandığını, `Run`'ın temiz döndüğünü, nil context ve dinleme hatasını kapsar.

### v1.5 — İç içe doğrulama ve genişletilmiş kurallar (tamamlandı)

`validate` etiketleri artık iç içe struct'ları, yeni skaler kuralları ve alanlar arası karşılaştırmayı destekler. Tüm kararlar derleme zamanında sabitlenir; runtime'da etiket ayrıştırma yoktur.

- `nested` kuralı değer, pointer, slice ve slice-of-pointer alt tiplerde `Validate() error` çağırır. Aynı pakette üretilecek metotlar, henüz tip bilgisinde yokken `internal/validate` tarafından tanınır; farklı paketlerde elle yazılmış metot kullanılır.
- Alt hatalar `validation.Collect` ile `address.city`, `items[0].name` gibi öneklenmiş alan yollarına dönüşür. Pointer `nil` ve slice içindeki `nil` öğeler sessizce atlanır.
- `url` ve `uuid` string kuralları `validation.URL` / `validation.UUID` yardımcılarına bağlanır. `gt`/`gte`/`lt`/`lte` sayısal karşılaştırma üretir.
- `eqfield`/`nefield`, aynı karşılaştırma ailesindeki (string, bool, sayı) başka bir alanı referans alır; bilinmeyen veya uyumsuz referans üretim hatasıdır.
- Nested slice alanlarında `min`/`max`/`len` uzunluk kuralları ile `nested` öğe doğrulaması aynı alanda birlikte kullanılabilir.
- `examples/hello`, opsiyonel `*Address` alanıyla iç içe doğrulamayı ve `address.city` hata yolunu uçtan uca gösterir.

### v1.6 — Multipart form ve dosya yükleme (tamamlandı)

`BindForm` artık `multipart/form-data` gövdelerini de kabul eder; yüklenen dosyalar `FormFile`/`FormFiles` ile okunur. Üretilen `BindForm(url.Values)` imzası değişmez, böylece v1 sözleşmesi korunur.

- Multipart gövde, `boundedReader` ile sınırlandıktan sonra `mime/multipart` ile ayrıştırılır; sonuç `Request.MultipartForm` üzerinde önbelleğe alınır. Metin alanları query değerleriyle birleştirilerek generated `BindForm`'a verilir.
- `http.File` tipi `Open`, `Bytes(limit)`, `DetectContentType` ve `Save(dir)` sunar. `Filename` dizin ve kontrol karakterlerinden arındırılır; `Save` `O_EXCL` ile yazar ve mevcut dosyanın üzerine yazmaz.
- `DetectContentType` genel türlerde ilk 512 baytı koklar ve `text/html` sonucunu `application/octet-stream`'e düşürür.
- Multipart olmayan isteklerde `FormFile` `ErrFileNotFound` döndürür (`400`); bozuk multipart `400`, desteklenmeyen içerik türü `415`, limit aşımı `413` olur.
- `examples/hello`, `POST /uploads` ile geçici dizine dosya kaydeden uçtan uca bir örnek içerir.

### v1.7 — Görseller, iskele ve paylaşılan sınır (tamamlandı)

- `github.com/Toolifya/bracket/imaging`: `Detect` ve `Thumbnail`; PNG/JPEG/GIF decoder'ları, bilinear ölçekleme, 50 MP sınırı ve tipli hatalar.
- `bracket new [options] [dir]`: dizin verilirse etkileşimsiz iskele, verilmezse Vite benzeri etkileşimli oluşturucu (proje adı, modül yolu, `minimal`/`api`/`web` şablonu). Yerel modül bulunursa `replace`, bulunmazsa yayınlanmış sürümü `require` eder. Dolu dizin reddedilir.
- `RateLimitStore` arayüzü, `MemoryRateLimitStore`, `SQLRateLimitStore`, `NewRateLimiterWithStore` ve `AllowContext`. SQL store `rate_limits` tablosunda koşullu `UPDATE` kullanır; eşzamanlı insert bir kez yeniden denenir.
- `examples/hello` `POST /uploads/gallery` ile çoklu dosya + `imaging.Detect` akışını gösterir.
- `cmd/bracket` `new` komutunu ve güncel kullanım metnini içerir.

### v1.8 — Kuyruk güvenilirliği (tamamlandı)

- `Worker.RetryDelay` taban alınarak üstel backoff üretilir (`2×`, `4×` …); `MaxRetryDelay` tavan koyar, `Backoff(attempt, base)` özel gecikme sağlar. Çarpım `time.Duration` sınırında kesilir.
- `DeadLetterQueue` verilirse tükenen veya bilinmeyen işler silinmek yerine ayrı kuyruğa taşınır; `DeadLetterName` adı, `OnDeadLetter` bildirimi yönetir. Push başarısız olursa kaynak iş silinmez (en az bir kez teslim).
- `Worker.Concurrency` N işi paralel işler; türetilmiş context ile iptal zinciri kurulur ve ilk ölümcül hata döner.
- Worker testleri backoff hesabını, gecikmenin uygulanmasını, dead-letter adı/yükünü, eşzamanlılık zirvesini ve iptali kapsar.

### v1.9 — HTTP metrikleri (tamamlandı)

- `github.com/Toolifya/bracket/metrics`: `Registry`, `Observe`, `Middleware`, `Handler` ve `Reset`; Prometheus metin formatında sayaç, histogram ve gauge üretir.
- `http.Context.Route` eklendi; metrik middleware'i eşleşen rota desenini etiketler, ham yolu değil. Eşleşmeyen istekler `unmatched` olur.
- `http_requests_total`, `http_request_duration_seconds` ve `http_active_requests` serileri deterministik sıralanır; etiketler Prometheus kurallarına göre kaçışlanır.
- `examples/hello` `GET /metrics` ucunu ve metrik middleware'ini kernel zincirinde kullanır.
- `/metrics` bir yetkilendirme katmanı değildir; dağıtımda korunmalıdır.

### v1.10 — Statik dosya servisi (tamamlandı)

- `Router.Static(prefix, dir)` diskten, `Router.StaticFS(prefix, fsys)` bir `fs.FS` (ör. `embed.FS`) üzerinden servis eder. İkisi de catch-all rotası kaydeder; statik segmentler öncelikli olduğu için diğer rotalarla çakışmaz.
- Disk servisi `os.Root` kullanır; `..`, NUL ve kök dışına çıkan sembolik bağlantılar `404` döner. Dizin listelemesi yapılmaz; dizinler `index.html` sunar.
- Yanıtlar `ETag`, `Last-Modified`, `Range` ve `If-None-Match` destekler; koşullu istek `304`, `HEAD` gövdesiz döner.
- `StaticFS` dosyayı belleğe okuyup `ServeContent` ile sunar; gömülü varlıklar için `fs.Sub` ile köklenir.
- Statik servis testleri dosya/dizin indeksi, içerik türü, ETag/304, `HEAD`, eksik dosya, symlink kaçışı ve önek/temizleme yardımcılarını kapsar.

### v1.11 — Geliştirme sunucusu ve sürekli worker (tamamlandı)

- `bracket serve [-addr] [-generate] [dir]`: hedef dizinde `go run .` çalıştırır; `ADDR` ve `BRACKET_ADDR` dışa aktarılır. `exec.CommandContext` + `Cancel` ile `SIGINT`, `WaitDelay` (5 sn) sonrası zorla sonlandırma uygulanır.
- `-generate` önce `bracket generate` çalıştırır; başarısız üretim sunucuyu başlatmaz.
- `queue.Worker.Run(ctx)`: `Work` ile mevcut birikimi boşaltır, boş kuyrukta `IdleDelay` (varsayılan `DefaultIdleDelay`, 1 sn) bekler ve iptalde `ctx.Err()` döner. `IdleDelay` alanı yoklama aralığını ayarlar.
- Testler `serve` komutunun dizin/argüman/env kurulumunu ve geçersiz dizini; `Run`'ın işi işleyip iptalde durmasını ve doğrulama hatalarını kapsar.

### v1.12 — Yanıt ve çerez yardımcıları (tamamlandı)

- `Context.Bytes` ham bayt + içerik türü, `Context.Stream` bir `io.Reader`'ı kopyalar, `Context.Download` ek (`Content-Disposition`) olarak sunar.
- `Context.Cookie`, `SetCookie` ve `DeleteCookie` istek/yanıt çerezlerini yönetir; `http.Cookie` `net/http.Cookie` alias'ıdır.
- `Download` dosya adı CR/LF, tırnak ve yol ayırıcılarından arındırılır; `filename*` RFC 5987 biçiminde kodlanır.
- `NoContent` nil context'te `ErrNilContext` döndürür. Testler bayt/akış/indirme, başlık enjeksiyonu, çerez okuma/yazma/silme ve nil context'i kapsar.

### v1.13 — Sorgu builder genişletmeleri (tamamlandı)

- `SelectBuilder.Join`/`LeftJoin` yapılandırılmış JOIN üretir; tablo ve iki sütun adı da tanımlayıcı olarak doğrulanır.
- `GroupBy` sütunları doğrular, `Having` parametreli koşul ekler. SQL sırası JOIN → WHERE → GROUP BY → HAVING → ORDER BY → LIMIT/OFFSET'tir.
- `SelectRaw` ve `RawColumns`, `COUNT(...)` gibi sabit ifadeler için doğrulamasız kaçış kapısıdır; değerler yine placeholder argümanıdır.
- Testler JOIN/LEFT JOIN, çoklu JOIN, GROUP BY/HAVING, `SelectRaw`/`RawColumns` ve geçersiz tanımlayıcı/argüman hatalarını kapsar.

### v1.14 — W3C tracing (tamamlandı)

- `github.com/Toolifya/bracket/tracing`: `SpanContext`, `Parse`, `Header`, `New`, `NewSpan`, `WithContext`, `FromContext` ve `Middleware`/`MiddlewareWith`.
- Geçerli gelen `traceparent` aynı izde yeni span başlatır ve örnekleme kararını korur; geçersiz/sıfır/desteklenmeyen değerler yeni iz üretir.
- Middleware span'ı istek context'ine yazar ve varsayılan `X-Trace-ID` yanıt başlığını ekler; başlık adı yapılandırılabilir veya boş bırakılarak kapatılabilir.
- Testler ayrıştırma/reddetme, yeni/alt span, context round-trip, middleware iz sürdürme/yenileme, başlık kapatma ve nil context'i kapsar.

### v1.15 — Flash, kuyruk cron'u ve migrate iskelesi (tamamlandı)

- `Session.Flash`/`GetFlash`/`Flashes`: değerler yalnızca bir sonraki isteğe taşınır. Middleware handler sonunda `_flash`/`_flash_new` kovalarını döndürür; tüketilmeyen değerler sonraki istekte düşer.
- `queue.Cron`: `scheduler.Parse` ile doğrulanan beş alanlı ifade; `PushIfDue` ve `Task(q)` ile işi kuyruğa devreder.
- `database.MigrateFromEnv`: `DATABASE_DRIVER` (varsayılan sqlite), zorunlu `DATABASE_DSN` ve `DATABASE_DIALECT` ile migration runner'ı açar/kapatır.
- `bracket new` çok paketli iskele üretir: kök `main.go`, `app/` (routes/handlers/migrations) ve `cmd/migrate/main.go`. Böylece migrate komutu `app.Migrations`'a generation sonrası erişir; tek paketteki tip denetimi döngüsü önlenir.
- `bracket serve -generate` artık `go generate ./...` çalıştırır, böylece iç içe paketlerdeki `//go:generate` yönergeleri de işler.

### v1.16 — Query binding ve filtre yardımcıları (tamamlandı)

- `Context.BindQuery`, üretilen `BindForm(url.Values)` metodunu query string ile çağırır ve ardından `Validate` çalıştırır. Gövde okunmaz; `form` etiketleri hem body hem query için tek sözleşmedir.
- `SelectBuilder` için `WhereNe`, `WhereGt/Gte/Lt/Lte` ve `WhereContains` eklendi. Tümü sütun adını tanımlayıcı olarak doğrular ve değeri placeholder argümanı olarak bağlar.
- `WhereContains` kullanıcı girdisindeki `%`, `_` ve `!` karakterlerini `ESCAPE '!'` ile kaçırır; böylece arama deseni genişletilemez.
- `examples/hello` `GET /search` rotası `SearchQuery` struct'ını query'den bağlar ve doğrulama hatasını `422` olarak döndürür.

### v1.17 — Token, timeout ve sayfalama (tamamlandı)

- `auth.SignToken`/`VerifyToken`/`VerifyTokenAt`: HMAC-SHA256 imzalı, süreli token'lar. `exp`/`iat` rezerve claim'lerdir, imza sabit zamanlı doğrulanır ve tipli hatalar döner.
- `middleware.Timeout(d)`: isteğe context deadline ekler. Handler/DB/HTTP çağrıları context'i onurlandırmalıdır; `context.DeadlineExceeded` `AsError` üzerinden `504`'e eşlenir.
- `database.Page`/`NewPage` ve `SelectBuilder.Paginate`: 1-tabanlı sayfalama; boyut varsayılan 20, üst sınır 100.
- `http.StatusGatewayTimeout` (504) eklendi.

### v1.18 — Tek uçuşlu cache ve görünüm opciyonları (tamamlandı)

- `cache.Loader` ve `GetOrLoad[T]`: eşzamanlı ıskalamalar tek `load` çağrısını paylaşır. Hatalar cache'lenmez; cache yazma hatası yutulur. Aynı anahtar farklı `T` ile istenirse `ErrLoaderTypeMismatch` döner.
- Üretilen `views_gen.go` artık `NewViews()` (değişmedi) ve `NewViewsWith(options ...view.Option)` sunar. `view.WithFuncs` ile özel şablon fonksiyonları eklenir; `NewViewsWith` rezerve addır.
- `generated_api.txt` yeni `NewViewsWith` imzasını içerir; `NewViews` imzası geriye dönük uyumludur.

### v1.19 — Medya servisi ve önek silme (tamamlandı)

- `Context.SendContent(name, modTime, io.ReadSeeker)` `http.ServeContent` üzerine kuruludur; Range, `HEAD`, `Last-Modified` ve `If-Modified-Since` destekler. Dosyanın açılması/kapatılması çağırana aittir.
- `cache.PrefixStore` ve `DeletePrefix` bellek ve SQL store'larında önekle anahtar siler. SQL'de `LIKE ... ESCAPE '!'` kullanılır; boş önek `ErrEmptyKey`, desteklemeyen store `ErrUnsupported`.
- `http.StatusPartialContent` (206) eklendi.

### v1.20 — Gzip sıkıştırma ve yanıt finalizer'ları (tamamlandı)

- `Context.OnFinish(fn)` finalizer kaydeder; `Kernel` bunları yanıt bittikten sonra, **panic recovery ve hata yönetiminden sonra**, ters sırada çalıştırır ve hataları loglar. Bu sıra sayesinde saran bir writer hata yanıtı yazıldıktan sonra kapatılabilir.
- `middleware.Compress`/`CompressWith`: `Accept-Encoding` ayrıştırması (`q` değerleri, `*`), içerik türü seçimi, `Content-Length` kaldırma, `Vary: Accept-Encoding`. Range, HEAD, 204/304, SSE, ikili içerik ve zaten kodlanmış yanıtlar atlanır.
- `compressWriter` `Flush` ve `Hijack` uygular; flush edilen bilinmeyen türlü akışlar sıkıştırılmaz.
- Panik yanıtı da geçerli gzip olarak gider; testler bunu ve `OnFinish` sırasını doğrular.

### v1.21 — Takılabilir compression codec'leri (tamamlandı)

- `Compressor` (`Encoding`, `NewWriter`) ve `CompressedWriter` (`io.WriteCloser` + `Flush`) arayüzleri eklendi. Framework hiçbir codec kütüphanesi import etmez.
- `Gzip(level)` ve `Deflate(level)` yerleşik codec'lerdir; varsayılan `Compress()` gzip kullanır.
- `CompressConfig.Compressors` ile sunucu tercih sırası verilir. `Accept-Encoding` `q` değerleri, `*` ve açık `q=0` kurallarına göre müzakere yapılır; eşitlikte önce gelen codec kazanır.
- Brotli, uygulamanın `Compressor` adaptörü sağlamasıyla `br` olarak sunulur; Go standart kütüphanesinde Brotli olmadığı için framework içinde gömülü değildir.
- Testler codec müzakeresini, özel bir XOR codec'i, deflate codec'ini ve mevcut gzip/atlamа davranışlarını kapsar.

### v1.22 — Storage medya akışı (tamamlandı)

- `storage.Statter` ve `storage.Seeker` opsiyonel arayüzleri eklendi; `Local` `Stat` ve `OpenSeeker` uygular. `OpenSeeker` `io.ReadSeekCloser` döndürür.
- `Disk` arayüzü değişmedi; yeni yetenekler tip iddiasıyla keşfedilir.
- `SendContent` ile birlikte storage'daki dosyalar Range/206, HEAD ve koşullu isteklerle sunulur; video seek senaryosu test edilir.

### v1.23 — Server-Sent Events (tamamlandı)

- `Context.EventStream` `text/event-stream` yanıtı başlatır; `Send`/`SendWithID` olayları, `Comment` keep-alive'ı, `Retry` yeniden bağlanma süresini yazar.
- `string`, `[]byte` ve `json.RawMessage` ham; diğer değerler JSON olarak kodlanır. Çok satırlı veriler `data:` satırlarına bölünür ve her olay flush edilir.
- `EventStream` eşzamanlı yazıma uygundur; `ErrResponseStarted`, `ErrNilEventStream` ve `ErrInvalidEvent` hataları eklendi.
- `Compress` SSE'yi sıkıştırmaz; örnek uygulamaya `/stream` endpoint'i eklendi.

### v1.24 — JPEG küçük resim (tamamlandı)

- `imaging.ThumbnailJPEG` aynı decode/ölçekleme yolunu kullanarak JPEG üretir; `DefaultJPEGQuality` 85'tir ve `quality=0` bu değeri seçer.
- JPEG'de alfa olmadığı için saydam pikseller beyaz zemine yerleştirilir; opak görseller ek kopya olmadan kodlanır.
- `ErrInvalidQuality` eklendi; geçersiz sınır/kalite hataları mevcut tipli hatalarla tutarlıdır.
- PNG ve JPEG yolları ortak `thumbnailImage` fonksiyonunu paylaşır; yerel benchmark'ta 512→128 JPEG, PNG'ye göre daha az bellek ve süre kullandı.

### v1.25 — Gövde sınırı middleware'i (tamamlandı)

- `middleware.BodyLimit(maxBytes)` istek gövdesini sınırlar. `Content-Length` aşımı handler çalışmadan `413` olur; bilinmeyen uzunluktaki gövdeler okuma sırasında `http.ErrBodyTooLarge` üretir.
- Sınır tam baytında gövde sorunsuz EOF'a ulaşır; fazladan bayt okuma reddedilir. Pozitif olmayan sınır middleware'i devre dışı bırakır.
- `BindJSON`/`BindForm` kendi varsayılan sınırlarını korur; global middleware bunların üzerine ek bir üst sınır koyar. Rota bazlı daraltma için `DecodeJSONLimit` ve `BindFormLimit` kullanılır.
- Örnek uygulamanın middleware zincirine 10 MiB `BodyLimit` eklendi.

### v1.26 — İmzalı medya URL'leri (tamamlandı)

- `auth.SignURL(rawURL, secret, ttl)` yola `exp` ve `sig` query parametreleri ekler. İmza kaçışlanmış yol ile kanonik query string üzerindedir; mevcut query parametreleri korunur ve imzaya dahil edilir. `ttl <= 0` süresiz URL üretir.
- `auth.VerifyURL`/`VerifyURLAt` imzayı ve süreyi doğrular. `ErrEmptyURLSecret`, `ErrMalformedURL`, `ErrInvalidURLSignature` ve `ErrExpiredURL` tipli hataları eklendi.
- `middleware.SignedURL(secret)` medya gruplarını imzalı URL'lerle korur; eksik/kurcalanmış/süresi dolmuş istekler `403`, boş secret `500` üretir. `SignedURLWith` deterministik saat verir.
- Örnek uygulamaya `/sign` ve `requireSignedURL` korumalı `/media/{path...}` rotaları eklendi; örnek testi imzalı ve imzasız erişimi doğrular.

### v1.27 — Sunucu tarafı WebSocket (tamamlandı)

- `github.com/Toolifya/bracket/websocket` RFC 6455 el sıkışması, maskeleme, 126/127 uzunluk kodlaması, parçalı mesajlar, ping/pong ve close el sıkışmasını uygular.
- `Upgrader` origin kontrolü, alt protokol seçimi ve varsayılan 1 MiB okuma sınırı sunar. Geçersiz el sıkışmaları bracket HTTP hatalarına dönüşür.
- `Conn` tek okuyucu ve eşzamanlı yazıcı modeliyle çalışır; metin UTF-8 doğrulaması ve protokol ihlallerinde uygun close kodları uygulanır.
- `http.ResponseWriter.Hijack` eklendi; yanıt `101` olarak işaretlenir ve `Compress` hijack'i devreder. Örnek uygulamaya `GET /ws` echo endpoint'i eklendi.

### v1.28 — Adlandırılmış rotalar ve URL üretimi (tamamlandı)

- `//bracket:route ... name=ad` sözdizimi eklendi. Adlar `[A-Za-z][A-Za-z0-9_.-]*` biçiminde, paket içinde tekil ve metot adına çevrilebilir olmalıdır.
- `internal/codegen` adlandırılmış rotalar için `urls_gen.go` üretir; `type URLs struct{}` altında PascalCase metotlar oluşturur. Ad yoksa dosya silinir.
- `http.PathFor(pattern, params...)` eklendi: tek segmentleri `url.PathEscape`, catch-all değerlerini segment segment kaçışlar. Eksik/fazla parametre programlama hatası olarak panic eder.
- Örnek uygulamaya `health`, `user.show`, `file` ve `media` adları eklendi; `Sign` handler'ı `URLs{}.Media(...)` kullanır.

### v1.29 — Açık kaynak yayına hazırlık (tamamlandı)

- Modül yolu `bracket` → `github.com/Toolifya/bracket` olarak değiştirildi; tüm import'lar, generator çıktıları, scaffold şablonları, test modülleri ve dokümantasyon güncellendi. `bracket.Module` sabiti eklendi.
- `bracket new`, yerel bir modül bulursa `replace`, bulamazsa yayınlanmış modülü `require` eden bir `go.mod` üretir. Dizin verilmezse etkileşimli olarak proje adı, modül yolu ve şablon sorar; `api` ve `web` şablonları ek dosyalar üretir.
- MIT lisansı, katkı rehberi, güvenlik politikası, davranış kuralları, issue/PR şablonları, Dependabot, CI, `Makefile`, `.editorconfig` ve `.gitattributes` eklendi.
- CI; format, vet, test, race, generator, doküman bağlantıları ve sıfır bağımlılık kontrolünü çalıştırır.
- README'ye İngilizce genel bakış, kurulum, badge'ler ve katkı/güvenlik bağlantıları eklendi. SMTP testindeki bağlantı yarışı giderildi.

## 8. Test Stratejisi

- Her paket kendi davranışını `go test` ile doğrular.
- Router testleri statik/parametre/catch-all önceliğini, backtracking'i, 404/405'i ve trailing slash normalizasyonunu kapsar.
- `PathFor` testleri statik/kök yolları, tek ve çoklu parametreleri, kaçışlamayı, catch-all slash davranışını ve eksik/fazla parametre paniklerini kapsar.
- URL generator testleri `name=` ayrıştırmasını, geçersiz/yinelenen adları, metot çakışmasını, parametre sanitizasyonunu, `urls_gen.go` üretimini ve ad kaldırıldığında dosya silinmesini kapsar.
- Codegen testleri geçici paketler üretir; hatalı annotation'ların kaynak konumuyla raporlandığını doğrular.
- Event generator testleri tip/fonksiyon konumu, imza doğrulaması, alias/generic/rezerve ad/import çakışması ve deterministik çıktıyı kapsar.
- Queue testleri dosya sürücüsünde round-trip, gecikme, atomik eşzamanlı sahiplenme, bozuk dosya ve doğrulamayı; SQL sürücüsünde fake driver ile claim/serbest bırakma/silme/clear ve bozuk payload'ı kapsar. Worker testleri başarı, yeniden deneme, deneme sınırı, bilinmeyen handler, panic, gecikmeli retry, üstel backoff, dead-letter ve eşzamanlılığı kapsar.
- Cache, mail ve storage testleri stdlib fake/gerçek dosya sistemiyle çalışır; üçüncü taraf paket yoktur.
- DI testleri geçici bir modülde `container_gen.go` üretir, derler ve `NewContainer`'ı çalıştırarak config varsayılanlarını ve zorunlu alanları doğrular.
- Validation testleri geçici bir modülde `validate_gen.go` üretir, derler ve geçerli/geçersiz girdileri çalıştırarak üretilen kuralları doğrular. İç içe doğrulama testleri değer/pointer/slice/slice-of-pointer biçimlerini, önekli hata yollarını, yeni skaler kuralları ve `eqfield`/`nefield` referanslarını kapsar.
- Form binding testleri geçici bir modülde `bind_gen.go` üretir, derler; string/bool/sayı/float, yerel adlandırılmış tipler, pointer ve slice alanlarını, gövde/query önceliğini, sınırları ve hata eşlemesini doğrular.
- `TestExampleIsUpToDate`, commit edilen `routes_gen.go`, `container_gen.go`, `validate_gen.go`, `bind_gen.go`, `migrations_gen.go`, `commands_gen.go`, `schedules_gen.go`, `policies_gen.go`, `views_gen.go` ve `events_gen.go` dosyalarının generator çıktısından ayrışmasını engeller.
- `TestGeneratedAPIBackwardCompatibility`, generator'ların ürettiği dışa açık bildirimleri golden API anlık görüntüsüyle karşılaştırır; v1 sözleşmesinin sessizce değişmesini engeller.
- Benchmark'lar `go test ./http ./cache ./event ./session ./middleware ./metrics ./tracing ./database ./validation ./imaging ./view -run '^$' -bench . -benchmem` ile çalışır; router, kernel, JSON/form binding, statik servis, oturum, rate limiter, metrik/tracing, SQL builder, doğrulama, thumbnail ve şablon render'ının sıcak yollarını ölçer.
- Uçtan uca yük testi `benchmarks/loadtest` ile bombardier üzerinden çalıştırılır; gerçek middleware yığınıyla `/health`, gzip, parametreli route, SQL builder araması, statik dosya, JSON bind/validate ve `/metrics` uçlarını ölçer. Google Cloud Shell sonuçları `benchmarks/loadtest/README.md` içinde kayıtlıdır.
- Auth testleri PBKDF2 tur/doğrulama, bozuk hash reddi, parametre sınırları ve politika bilinmeyen ad davranışını kapsar.
- View testleri layout/partial derlemesini, otomatik kaçışı, yalnızca başarılı render'da yanıt yazılmasını, bilinmeyen sayfayı ve generator'ın eksik/rezerve/geçersiz şablon hatalarını kapsar.
- Session testleri bellek store kopyalama/süre/silme, SQL store fake driver'la round-trip/süre/bozuk veri, çerez nitelikleri, kimlik rotasyonu, destroy ve middleware yazma hatasını kapsar.
- `RequestID` testleri gelen kimliği koruma/geçersiz kimliği değiştirme, benzersizlik ve log entegrasyonunu; `SecureHeaders` testleri varsayılan/özel/atlanan başlıkları ve CR/LF reddini kapsar.
- `CSRF` testleri güvenli istekte kararlı token, eksik/yanlış token reddi, başlık ve form kabulü, özel adlar, oturum zorunluluğu ve rotasyon sonrası eski token'ın geçersizliğini kapsar.
- `RateLimiter` testleri sabit pencere, bağımsız anahtarlar, kapasite sınırı, eşzamanlı yarış, doğrulama, middleware başlıkları ve `429`/`Retry-After` davranışını kapsar.
- CORS testleri kesin/wildcard/dinamik origin eşleşmesini, basit istek başlıklarını, preflight kabul/ret ayrımını, metot/başlık doğrulamasını, `MaxAge` sınırını, `Vary` yinelenmesini, yapılandırma doğrulamasını ve nil context'i kapsar.
- Sunucu testleri varsayılan/özelleştirilmiş zaman aşımlarını, graceful shutdown sırasında uçuştaki isteğin tamamlanmasını, nil context ve dinleme hatasını kapsar.
- Multipart dosya testleri metin alanı birleştirmesini, dosya erişimini, çoklu dosyayı, önbelleği, limit/hata eşlemesini, dosya adı arındırmayı ve güvenli kaydetmeyi kapsar.
- Imaging testleri PNG/JPEG tespitini, yatay/dikey ölçek oranlarını, sınır içi yeniden kodlamayı, PNG/JPEG çıktısını, saydamlığın beyaza düzleştirilmesini, kalite doğrulamasını ve hata değerlerini kapsar.
- Rate-limit store testleri bellek kapasitesi ve context hatasını, store hatasının middleware'de `500`'e eşlenmesini ve sahte SQL sürücüsüyle UPDATE/INSERT/SELECT akışını kapsar.
- Scaffold testi üretilen projede `go generate` ve `go build` çalıştırarak iskelenin gerçekten derlendiğini doğrular.
- Metrik testleri sayaç/histogram/gauge çıktısını, rota deseni etiketlemesini, 404 `unmatched` davranışını, etiket kaçışını, `Reset`'i ve eşzamanlı `Observe`'u kapsar.
- Statik testleri dosya ve dizin indeksini, içerik türünü, ETag/304'ü, `HEAD`'i, eksik dosyayı, kök dışına çıkan symlink'i ve önek temizleme yardımcılarını kapsar.
- `serve` testleri komutun çalışma dizinini, argümanlarını, `ADDR`/`BRACKET_ADDR` ortamını ve geçersiz dizin davranışını kapsar. `Worker.Run` testleri işi işleyip iptalde `context.Canceled` döndüğünü ve nil/iptal doğrulamasını kapsar.
- Yanıt/çerez testleri `Bytes`/`Stream`/`Download` çıktısını, indirme adı arındırmasını, çerez okuma-yazma-silme davranışını ve nil context hatalarını kapsar.
- Sorgu builder testleri JOIN/LEFT JOIN, çoklu JOIN, GROUP BY/HAVING, `SelectRaw` ve geçersiz tanımlayıcı/argüman hatalarını kapsar.
- Query binding testleri query değerlerini, gövdenin yok sayılmasını, doğrulamayı ve eksik binder/nil context hatalarını; filtre testleri karşılaştırma yardımcılarını ve `WhereContains` joker kaçışını kapsar.
- Token testleri imzala/doğrula, kurcalama, yanlış secret, süre aşımı, süresiz token, rezerve claim ve bozuk/eksik secret hatalarını kapsar.
- URL imza testleri yol/query korumasını, query ve yol kurcalamasını, yanlış secret'ı, süre aşımını, süresiz URL'leri, mevcut parametrelerin korunmasını, fragment'in imzaya girmemesini ve mutlak hedefleri kapsar.
- `SignedURL` testleri geçerli imzayı, eksik/kurcalanmış/süresi dolmuş imzayı, süresiz URL'yi, boş secret'ı ve nil context'i kapsar; örnek testi `/sign` → `/media/{path...}` akışını doğrular.
- Timeout testleri deadline eklenmesini, `DeadlineExceeded` → `504` eşlemesini, devre dışı bırakmayı ve nil context'i; sayfalama testleri normalizasyon, offset/limit ve `Paginate` SQL'ini kapsar.
- `Problem` testleri `ProblemHandler` alanlarını, doğrulama `errors` üyesini, özel `Problem`/extension değerlerini, bilinmeyen hata sızıntısını, `AsError` eşlemesini, nil context ve yazılmış yanıtı kapsar.
- DI handler testleri `@Controller.Method` ayrıştırmasını, geçersiz sözdizimini, container'dan çözümlemeyi, `RegisterRoutesWith` üretimini ve eksik controller hatasını kapsar.
- `ClientIP` testleri güvenilmeyen eşte başlık yoksaymayı, güvenilir zincirde sağdan sola çözümlemeyi, tümü güvenilir zinciri, IPv4/IPv6/port/tırnak normalizasyonunu, özel başlığı, yapılandırma hatalarını, nil context ve `ClientIPKey` entegrasyonunu kapsar.
- `BodyLimit` testleri tam sınırda okumayı, `Content-Length` aşımını, chunked/yanlış bildirilmiş uzunluğu, `BindJSON` ile `413` eşlemesini, devre dışı bırakmayı, gövdesiz isteği, `Close` devrini ve nil context'i kapsar.
- Cache loader testleri cache hit, single-flight, hata sonrası retry, bekleyen iptal, tip uyuşmazlığı ve doğrulama hatalarını kapsar.
- View generator testleri `NewViews`/`NewViewsWith` imzalarını ve `NewViewsWith` rezerve ad denetimini kapsar.
- `SendContent` testleri içerik türü, Range/206, `HEAD`, `If-Modified-Since`/304 ve nil argümanları; `DeletePrefix` testleri bellek/SQL önek eşleşmesini, literal joker karakterleri ve doğrulama hatalarını kapsar.
- `OnFinish` testleri ters sırayı ve panik sonrası çalışmayı; `Compress` testleri sıkıştırma/atlamayı, `Content-Length` kaldırmayı, `Vary`'ı, `Accept-Encoding` ayrıştırmasını ve panik yanıtının geçerli gzip olmasını kapsar.
- `EventStream` testleri başlıkları, flush'ı, ham/JSON/çok satırlı veriyi, kimlik/retry alanlarını, geçersiz alanları, eşzamanlı yazımı ve `Compress`'in SSE'yi atlamasını kapsar.
- WebSocket testleri el sıkışma/accept anahtarını, origin ve alt protokol seçimini, metin/binary/parçalı mesajları, ping/pong'u, close kodlarını, maskeleme ve protokol ihlallerini, okuma sınırını, genişletilmiş uzunlukları ve `Compress` üzerinden hijack'i kapsar. Örnek testi `/ws` echo akışını gerçek TCP bağlantısıyla doğrular.
- Codec müzakeresi testleri `q`/`*`/`q=0` kurallarını, sunucu tercih sırasını ve özel bir codec ile deflate'i kapsar.
- Storage stream testleri `Stat`/`OpenSeeker`, geçersiz yol/eksik dosya/iptal hatalarını ve `SendContent` ile Range/206 akışını kapsar.
- Tracing testleri `traceparent` ayrıştırma/reddetme, yeni/alt span üretimi, context taşıma, middleware'in izi sürdürmesi/yenilemesi ve yanıt başlığını kapsar.
- Flash testleri bir sonraki istekte teslim, tek tüketim, tüketilmeyen değerin düşmesi ve middleware rotasyonunu kapsar.
- Cron testleri ifade/ad doğrulamasını, `PushIfDue` eşleşmesini, payload kopyalamayı ve `scheduler.Task` entegrasyonunu kapsar.
- `MigrateFromEnv` testleri eksik DSN/geçersiz dialect hatalarını ve fake sürücüyle migration uygulamasını; scaffold testi çok paketli iskelede `go generate ./...` ve `go build ./...` çalıştırmayı kapsar.
- Hiçbir test üçüncü taraf paket kullanmaz.

## 9. Bilinçli Sınırlar

- Annotation ifadeleri boşluk içeremez. Karmaşık kurulumlar normal Go koduyla yapılır.
- Route tablosu başlangıçta kurulur; sıcak yeniden yükleme hedeflenmez.
- Reflection'sız DI, dinamik fabrikaları desteklemez; tipler ve constructor'lar derleme zamanında bilinmelidir.
- Container taraması tek paket kapsamındadır; sağlayıcılar tüketicilerle aynı pakette tanımlanmalıdır.
- Config yalnızca ortam değişkenlerinden okunur; dosya tabanlı config desteklenmez.
- Validation skaler, slice, map, pointer ve iç içe struct alanlarını kapsar; map değerlerinin içi ve interface alanlar yalnızca alan düzeyi kurallarla (`required`, `len` vb.) denetlenir.
- Form binding `application/x-www-form-urlencoded` ve `multipart/form-data` metin alanlarını, pointer ve slice alanlarını kapsar; iç içe struct, map, interface ve dizi alanları desteklenmez. Yüklenen dosyalar `FormFile`/`FormFiles` ile ayrıca okunur.
- `ClientIP` yalnızca yapılandırılmış güvenilir proxy sınırına güvenir; proxy zincirinin doğruluğu altyapıya aittir. Tüm zincir güvenilirse en soldaki adres seçilir ve `X-Forwarded-For` istemci tarafından doldurulmuş olabilir.
- `BodyLimit` yalnızca bayt sayısını sınırlar; rota, içerik türü veya alan bazlı otomatik limit uygulamaz. Daha dar rota sınırları `DecodeJSONLimit`/`BindFormLimit` ile verilir.
- `auth.SignURL` yalnızca yolu ve query string'i imzalar; host'u, HTTP metodunu veya istemci kimliğini bağlamaz. İmzalı URL süresi dolana kadar tekrar kullanılabilir; tek kullanımlık veya kullanıcıya bağlı biletler uygulama tarafında ek claim/doğrulama gerektirir. `exp` ve `sig` parametre adları rezervedir.
- `urls_gen.go` yalnızca path üretir; query ve fragment eklemez. `URLs` tipi ve üretilen metot adları rezervedir. Adlandırılmış rota yoksa dosya oluşturulmaz.
- WebSocket yalnızca sunucu tarafında ve HTTP/1.1 üzerinde desteklenir (`github.com/Toolifya/bracket/websocket`); istemci ve HTTP/2 WebSocket (RFC 8441) kapsam dışıdır. SSE için `Context.EventStream` vardır.
- WebP/AVIF codec'leri standart kütüphanede yoktur; `imaging` PNG/JPEG/GIF decoder'ları ve PNG/JPEG encoder'ları sunar.
- Framework, `net/http` davranışlarını gizlemez; kaçış kapısı her zaman standart kütüphanedir.
