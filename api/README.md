# Cinelog API

REST API untuk Cinelog: akun dan JWT, pencarian dan detail dari TMDB, library pribadi, progres episode, statistik, follow, like, komentar, dan notifikasi. Environment-nya ada di README utama.

```bash
cp .env.example .env
go run .
go vet ./... && go test ./...
```

Poster dan backdrop dari TMDB diunduh sekali ke `uploads/` saat judul masuk library, lalu dilayani dari `/uploads`. Tabel `movies` dan `user_lists` dipetakan ke model `Media` dan `UserMediaEntry`.

## Membersihkan data

`cmd/cleanse` merapikan status yang tidak valid, rating di luar 0 sampai 10, baris yatim, dan hitungan episode. Tanpa `-apply` program hanya menampilkan apa yang akan diubah; dengan `-apply` semua perubahan dijalankan dalam satu transaksi.

```bash
go run ./cmd/cleanse                              # lihat saja
go run ./cmd/cleanse -apply                       # terapkan
go run ./cmd/cleanse -apply -prune-unused-media   # sekalian hapus cache judul yang tidak ada di library siapa pun
go run ./cmd/cleanse -reset -confirm=CONFIRM_RESET   # kosongkan semua tabel
```
