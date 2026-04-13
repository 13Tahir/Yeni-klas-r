# GoLearn - Uzaktan Eğitim Platformu REST API

Öğrenci: Tahir Doğan
Okul No: 24080410005

---

## 🚀 Proje Hakkında
Bu proje, laboratuvar standartlarına uygun olarak 13 adımda geliştirilmiş, Golang ve Gin Web Framework kullanılarak oluşturulmuş üretime hazır (production-ready) bir Uzaktan Eğitim REST API servisidir.

### ✨ Kullanılan Teknolojiler
- **Dil:** Go (Golang 1.22+)
- **Web Framework:** Gin
- **Veritabanı & ORM:** SQLite + GORM
- **Güvenlik:** JWT (JSON Web Tokens) & bcrypt
- **Gerçek Zamanlı İletişim:** gorilla/websocket
- **Güvenlik / Rate Limiting:** golang.org/x/time/rate
- **Dokümantasyon:** Swagger (swaggo/gin-swagger)
- **Konteynerizasyon:** Docker & Docker Compose

---

## 📦 Kurulum ve Çalıştırma

Bilgisayarınızda **Docker** kuruluysa hiçbir Go bağımlılığına ihtiyaç duymadan projeyi anında çalıştırabilirsiniz.

Terminali açın ve proje dizininde şu komutu çalıştırın:
```bash
docker-compose up -d --build
```

API başarıyla `http://localhost:8080` adresinde ayağa kalkacaktır.

### Swagger Dokümantasyonu
API ile ilgili tüm detayları Swagger arayüzünde görebilirsiniz:
👉 [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

---

## 🛡️ Yetkilendirme (RBAC) ve Sistem Özellikleri
- Öğretmenler (`teacher` rolü) kurs oluşturabilir, ders ekleyebilir, sınav hazırlayabilir.
- Öğrenciler (`student` rolü) ders içeriklerini tamamlayıp `Progress` ilerlemelerini veritabanına kaydedebilir ve Quizleri çözerek notlarını görebilir.
- Öğrencilerin rotalarına dışarıdan izinsiz erişim `AuthRequired` ara katmanı ile, eğitimcinin rotalarına erişim ise `TeacherOnly` isimli Role Based Access Control mimarisi ile engellenmiştir.
- Sisteme aşırı yüklenmeleri engellemek adına IP bazlı Token-Bucket `Rate Limit` kalkanı oluşturulmuştur.
