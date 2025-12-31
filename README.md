# Thor Scraper v2

Tor ağı üzerinden web scraping ve CTI (Cyber Threat Intelligence) amaçlı veri toplamak için geliştirilmiş bir Go (Golang) aracıdır.  
Bu araç özellikle **.onion servisleri** üzerinde analiz, link çıkarımı ve IOC üretimi için tasarlanmıştır.

---

## 🚀 Özellikler

- Tor (SOCKS5) üzerinden anonim bağlantı
- `targets.txt` dosyasından çoklu hedef okuma
- HTML içeriğini otomatik indirme
- Headless Chrome (chromedp) ile ekran görüntüsü alma
- Sayfa içi link çıkarımı
- `.onion` link filtreleme
- Onion domain IOC (Indicator of Compromise) üretimi
- IOC’leri JSON formatında dışa aktarma
- Zaman damgalı **scan_report.log** ile detaylı loglama
- Özel User-Agent desteği
- Hata toleranslı ve modüler yapı

---

## 📁 Proje Yapısı

```text
thor-scraper-v2/
│
├── main.go
├── targets.txt
├── scan_report.log
├── go.mod
├── go.sum
│
└── output/
    ├── html/
    ├── screenshots/
    ├── links.txt
    ├── links_onion.txt
    └── ioc_onion.json
```

---

## ⚙️ Gereksinimler

- Go **1.20+**
- Tor Browser (çalışır durumda)
- Windows / Linux / macOS

Tor servisinin şu portta çalışması beklenir:

```text
127.0.0.1:9150
```

---

## 🛠 Kurulum

Projeyi klonlayın:

```bash
git clone https://github.com/mgrsy61/go-web-scraper.git
cd thor-scraper-v2
```

Gerekli bağımlılıkları yükleyin:

```bash
go mod tidy
```

---

## ▶️ Kullanım

1. **Tor Browser’ı açın**
2. `targets.txt` içine analiz edilecek URL’leri ekleyin
3. Programı çalıştırın:

```bash
go run main.go
```

---

## 🧾 Loglama

Her hedef için işlem durumu `scan_report.log` dosyasına yazılır.

Örnek kayıt:

```text
2025-12-30T13:35:18Z | http://exampleonion.onion | SUCCESS | 200 OK
```

---

## 📊 Üretilen Çıktılar

- **HTML içerikleri:** `output/html/`
- **Ekran görüntüleri:** `output/screenshots/`
- **Tüm linkler:** `output/links.txt`
- **Onion linkler:** `output/links_onion.txt`
- **IOC çıktısı (JSON):** `output/ioc_onion.json`

---

## 🔐 OpSec Notları

- Tüm HTTP istekleri Tor üzerinden yapılır
- Gerçek IP sızıntısı engellenmiştir
- User-Agent manuel olarak ayarlanmıştır
- Headless Chrome proxy ile çalıştırılır

---

## 📌 Kullanım Amacı

Bu proje:

- CTI çalışmaları
- Dark Web gözlemi
- Onion servis keşfi
- IOC üretimi
- Akademik ve eğitim amaçlı analizler

için geliştirilmiştir.

---

## ⚠️ Yasal Uyarı

Bu araç **yalnızca eğitim, araştırma ve savunma amaçlıdır**.  
Yasa dışı kullanım tamamen kullanıcının sorumluluğundadır.

---

## 👤 Geliştirici

**GitHub:** https://github.com/mgrsy61
