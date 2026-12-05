# Bracket dokümantasyon sitesi

Tamamen statik; harici bağımlılık veya build adımı yoktur.

Kaynak ve katkı: [github.com/Toolifya/bracket](https://github.com/Toolifya/bracket). Lisans: [MIT](../LICENSE).

## Dil / Language

- [English](../README.md)
- [Türkçe](../README.tr.md)
- [Deutsch](../README.de.md)
- [Español](../README.es.md)
- [Français](../README.fr.md)
- [日本語](../README.ja.md)
- [简体中文](../README.zh-CN.md)

Dokümantasyon sayfasında sağ üstteki dil seçicisiyle aşağıdaki sayfalar arasında geçiş yapılır. Türkçe ve İngilizce sayfalar ayrıntılı; diğer diller özet + bağlantı sayfalarıdır.

## Görüntüleme

Doğrudan `docs/index.html` dosyasını tarayıcıda açabilirsiniz. Yerel bir sunucu ile açmak daha sağlıklıdır:

```bash
cd docs
python3 -m http.server 8080
# http://localhost:8080
```

## Yapı

```
docs/
  index.html          Türkçe dokümantasyon (giriş, rehberler, referans)
  en/index.html       English documentation
  de/index.html       Deutsch
  es/index.html       Español
  fr/index.html       Français
  ja/index.html       日本語
  zh-CN/index.html    简体中文
  howto.md            Kısa kullanım desenleri (DI handler, hata, CSRF, doğrulama)
  assets/
    styles.css        Tema değişkenleri, responsive düzen, kod/tablo/callout stilleri
    app.js            Tema, mobil menü, arama, scrollspy, kod kopyalama ve renklendirme
```

## Özellikler

- Açık/koyu tema; tercih `localStorage`'da saklanır.
- Sol menüde canlı arama (`/` kısayolu) ve scrollspy ile aktif bölüm vurgusu.
- Kod bloklarında dil etiketi, kopyalama düğmesi ve harici kütüphane olmadan hafif sözdizimi renklendirmesi.
- Mobilde açılır menü (scrim + `Esc` ile kapanır), okuma ilerleme çubuğu ve yukarı çık düğmesi.
- Yazdırma stilleri ve `prefers-reduced-motion` desteği.

İçerik `README.md`, `DESIGN.md` ve `CHANGELOG.md` ile `v1.0.0` davranışına göre hazırlanmıştır.
