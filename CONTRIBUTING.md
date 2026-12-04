# Contributing to Bracket

Thank you for considering a contribution. Bracket is a zero-dependency Go web
framework; small, well-tested changes with a clear motivation are the easiest
to review.

## Quick rules (English)

- Use only the Go standard library in the framework. Test-only helpers are fine.
- Add or update tests for every behavior change.
- Keep the compile-time model: no runtime route scanning, reflection-based DI or
  service locator.
- Run `gofmt`, `go vet`, `go test ./...` and the generator check before opening a
  pull request.
- Update `README.md`, `DESIGN.md` and `CHANGELOG.md` when the public contract
  changes.

## Geliştirme ortamı

Go 1.24 veya üstü gerekir.

```bash
git clone https://github.com/Toolifya/bracket.git
cd bracket

gofmt -l .
go vet ./...
go test ./...
go run ./cmd/bracket generate -check ./examples/hello
```

Yarış dedektörü ile çekirdek paketler:

```bash
go test -race ./...
```

Örnek uygulamayı çalıştırmak için:

```bash
go generate ./examples/hello
go run ./examples/hello
```

## Proje ilkeleri

- **Sıfır bağımlılık.** `go.mod` içinde üçüncü taraf `require` bulunmamalıdır.
- **Derleme zamanı.** Route, DI, config, validation, form, migration, komut,
  görev, politika, görünüm ve event üretimi derleme zamanında yapılır.
- **Standart kütüphane kaçış kapısı.** `net/http` davranışları gizlenmez.
- **Küçük ve odaklı paketler.** Her paket tek bir sorumluluk taşır.
- **Geriye dönük uyumluluk.** `v1` API sözleşmesi korunur; kaldırma gerekiyorsa
  önce `Deprecated:` işareti ve sonraki major sürüm gerekir.

## Değişiklik türleri

### Hata düzeltmesi

- Hatayı gösteren bir test ekleyin.
- Davranış değişiyorsa `CHANGELOG.md` içine kısa bir not ekleyin.
- API imzası değişmemelidir.

### Yeni özellik

- Önce `DESIGN.md` içinde sözleşmeyi tanımlayın.
- Testleri, uygulamayı ve dokümantasyonu birlikte ekleyin.
- `bracket.go` içindeki `Version` sabitini ve gerekli dokümanları güncelleyin.
- Yeni bir API ekliyorsanız `internal/codegen/testdata/generated_api.txt`
  golden dosyasını yalnızca bilinçli bir sözleşme değişikliğinde güncelleyin:

```bash
UPDATE_GENERATED_API=1 go test ./internal/codegen \
  -run TestGeneratedAPIBackwardCompatibility -count=1
```

### Kod üretimi değişikliği

- `go generate ./examples/hello` çalıştırın.
- Üretilen `*_gen.go` dosyalarını commit edin.
- `go run ./cmd/bracket generate -check ./examples/hello` temiz olmalıdır.
- Geçici modül kullanan codegen testlerinin `go.mod` yollarını kontrol edin.

## Pull request kontrol listesi

- [ ] `gofmt -l .` çıktısı boş.
- [ ] `go vet ./...` geçiyor.
- [ ] `go test ./...` geçiyor.
- [ ] Race testleri geçiyor.
- [ ] Generator `-check` geçiyor.
- [ ] Yeni davranış için test var.
- [ ] Dokümantasyon ve `CHANGELOG.md` güncellendi.
- [ ] Üçüncü taraf bağımlılık eklenmedi.
- [ ] Commit mesajı değişikliği kısa ve açık biçimde anlatıyor.

## Commit mesajları

Kısa, emir kipinde ve kapsam belirten mesajlar tercih edilir:

```text
http: add PathFor catch-all escaping
middleware: skip compression for WebSocket upgrades
codegen: generate urls_gen.go for named routes
docs: document signed media URLs
```

## Lisans ve davranış

Katkılar MIT lisansı altında kabul edilir. Ayrıntılar için [LICENSE](LICENSE)
dosyasına bakın. Katılımcıların [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
kurallarına uyması beklenir.
