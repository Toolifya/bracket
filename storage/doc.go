// Package storage provides a small disk abstraction over io/fs.
//
// Local, tek bir kök dizin altında güvenli yol çözümlemesi yapar; sembolik
// bağlantılar kökün dışına çıkamaz. Uygulama diskleri kendi kurulumuyla
// oluşturur.
package storage
