// Package view renders embedded html/template views with explicit layout and
// partial contracts.
//
// Şablonlar uygulama binary'sine embed edilir; çalışma zamanında disk taranmaz.
// New her sayfayı layout ve partial'larla birlikte bir kez derler; Render önce
// tampona yazar, böylece şablon hatası yarım yanıt bırakmaz.
package view
