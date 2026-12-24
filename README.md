# Cinelog

Catatan film dan serial TV: daftar tontonan, progres episode, rating 0 sampai 10, jadwal episode berikutnya, dan profil publik yang bisa di-follow. Data film diambil dari TMDB.

| Folder | Isi |
|---|---|
| `api/` | REST API, Go + Fiber + GORM. PostgreSQL lewat `DB_DSN`, atau SQLite kalau `DB_DSN` kosong |
| `app/` | Web, Nuxt 3 (tanpa SSR) + Pinia |
| `mobile/` | Aplikasi Android, Flutter |
| `k8s/` | Manifest Minikube |
| `.woodpecker/` | Pipeline: test lalu deploy ke Minikube saat `main` berubah |

## Menjalankan dengan Docker

```bash
cp api/.env.example api/.env   # isi TMDB_API_KEY, JWT_SECRET, dan DB_DSN
cp app/.env.example app/.env   # NUXT_PUBLIC_API_BASE=http://localhost:8000
docker compose up --build
```

Web di http://localhost:3001, API di http://localhost:8000. Poster dan avatar disimpan di volume `cinelog_api_uploads`. Untuk SQLite, isi `DB_DSN=/app/data/cinelog.db` supaya database ikut tersimpan di volume `cinelog_api_data`; tanpa itu file-nya hilang saat container dibuat ulang.

## Environment API

| Variabel | Keterangan |
|---|---|
| `TMDB_API_KEY` | Wajib. API key v3 dari themoviedb.org |
| `JWT_SECRET` | Wajib. String acak, minimal 32 karakter. Token berlaku 72 jam |
| `DB_DSN` | DSN PostgreSQL, atau path berakhiran `.db` untuk SQLite. Kosong berarti SQLite `cinelog.db` di folder kerja |
| `PORT` | Default `3000` |
| `CORS_ORIGINS` | Daftar origin dipisah koma. Kosong berarti semua origin |
| `DB_LOG_LEVEL` | `silent`, `error`, `warn` (default), atau `info` |
| `TMDB_BACKGROUND_ENRICH` | `off` mematikan pengambilan durasi dan genre di background |

Setiap route API bisa dipanggil dengan atau tanpa awalan `/api`. Daftar lengkapnya ada di `registerAppRoutes` dalam `api/main.go`.

## Test

```bash
cd api && go vet ./... && go test ./...
```

## Deploy

- Minikube: `./deploy_k8s.sh` membangun kedua image, memuatnya ke Minikube, lalu menerapkan `k8s/`. Rahasia API dibaca dari `k8s/secret.yaml`, yang tidak ikut di repo.
- Woodpecker menjalankan langkah yang sama per folder, setelah `go test` lolos.
- VPS tanpa container: `deploy-api.sh` (systemd) dan `deploy-fe.sh` (PM2).
- APK Android dilayani web dari `app/public/downloads/`. File itu tidak masuk repo; buat dengan `flutter build apk --release` di `mobile/`.
