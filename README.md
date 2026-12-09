# 🎬 Cinelog - Movie & TV Show Tracking Platform

Dokumentasi lengkap sistem **Cinelog**, platform pelacak film & TV series berbasis **Go (Fiber + GORM)** API, **Nuxt 3 (Vue 3 + Pinia)** Web App, dan **Flutter** Mobile App.

---

## 📐 Arsitektur Sistem

```text
               +----------------------------------+
               |        TheMovieDB (TMDB) API     |
               +----------------------------------+
                                 ^
                                 | HTTP Fetch (Search/Detail/Seasons)
                                 v
+------------------+   HTTP    +----------------------------------+   GORM   +-------------------+
|  Nuxt 3 Web App  | <-------> |       Go Fiber API (/api)        | <------> |  MySQL / SQLite   |
+------------------+           +----------------------------------+          +-------------------+
                                 ^                                                     ^
+------------------+   HTTP      | Storage Gambar Lokal                                | Metadata & User
|  Flutter Mobile  | <-----------+ (/uploads/posters & /uploads/backdrops)             | Watchlist Lists
+------------------+
```

---

## 🗄️ 1. Struktur & Skema Database

### Entity Relationship Diagram (ERD)
- **`users`** (1) ───< **`user_lists`** (M) >─── (1) **`movies`**

---

### A. Tabel `users`
Menyimpan data otentikasi dan akun pengguna.

| Nama Kolom | Tipe Data | Constraint | Keterangan |
|---|---|---|---|
| `id` | `uint` | PRIMARY KEY, AUTO_INCREMENT | ID unik pengguna |
| `username` | `varchar(191)` | UNIQUE, NOT NULL | Username akun |
| `email` | `varchar(191)` | UNIQUE, NOT NULL | Alamat email |
| `password` | `varchar(255)` | NOT NULL | Password terenkripsi (Bcrypt) |
| `created_at` | `timestamp` | - | Waktu akun dibuat |
| `updated_at` | `timestamp` | - | Waktu akun diperbarui |

---

### B. Tabel `movies`
Menyimpan cache metadata media (Movie atau TV Series) yang telah disimpan ke sistem.

| Nama Kolom | Tipe Data | Constraint | Keterangan |
|---|---|---|---|
| `id` | `uint` | PRIMARY KEY, AUTO_INCREMENT | ID internal database |
| `tmdb_id` | `int` | INDEX (`idx_tmdb_type`), NOT NULL | ID resmi dari TMDB |
| `media_type` | `varchar(10)` | INDEX (`idx_tmdb_type`), DEFAULT `'movie'` | Tipe media: `"movie"` atau `"tv"` |
| `title` | `varchar(255)` | NOT NULL | Judul film / nama TV show |
| `overview` | `text` | - | Sinopsis / ringkasan cerita |
| `release_date` | `varchar(50)` | - | Tanggal rilis awal (YYYY-MM-DD) |
| `poster_path` | `varchar(255)` | - | Relative path poster TMDB |
| `backdrop_path` | `varchar(255)` | - | Relative path backdrop TMDB |
| `local_poster_path` | `varchar(255)` | - | Path poster lokal VPS (`/uploads/posters/...`) |
| `local_backdrop_path` | `varchar(255)` | - | Path backdrop lokal VPS (`/uploads/backdrops/...`) |
| `vote_average` | `double` | - | Rating bawaan TMDB (0.0 - 10.0) |
| `director` | `varchar(255)` | - | Nama Sutradara / Pembuat Series |
| `cast` | `text` | - | Daftar 5 Pemeran Utama |
| `total_seasons` | `int` | DEFAULT `0` | Jumlah Season (TV Show) |
| `total_episodes` | `int` | DEFAULT `0` | Jumlah Total Episode (TV Show) |
| `next_air_date` | `varchar(50)` | - | Tanggal tayang episode berikutnya |
| `next_episode_name` | `varchar(255)` | - | Judul episode berikutnya |
| `media_status` | `varchar(50)` | - | Status produksi (`Returning Series`, `Ended`, `Released`) |
| `created_at` | `timestamp` | - | Waktu tersimpan di DB |
| `updated_at` | `timestamp` | - | Waktu metadata diperbarui |

---

### C. Tabel `user_lists`
Menyimpan daftar tontonan personal setiap pengguna (Watchlist, Progres Episode, & Rating).

| Nama Kolom | Tipe Data | Constraint | Keterangan |
|---|---|---|---|
| `id` | `uint` | PRIMARY KEY, AUTO_INCREMENT | ID unik item watchlist |
| `user_id` | `uint` | FOREIGN KEY (`users.id`), INDEX UNIQUE (`idx_user_movie`) | Relasi ID pengguna |
| `movie_id` | `uint` | FOREIGN KEY (`movies.id`), INDEX UNIQUE (`idx_user_movie`) | Relasi ID media |
| `status` | `varchar(20)` | DEFAULT `'plan_to_watch'` | Status: `watching`, `completed`, `plan_to_watch`, `on_hold`, `dropped` |
| `rating` | `decimal(3,1)` | DEFAULT `0.0` | **Rating Bintang Pengguna (1.0 - 5.0)** |
| `favorite` | `boolean` | DEFAULT `false` | Tandai item favorit (`true`/`false`) |
| `notes` | `text` | - | Catatan / ulasan pribadi pengguna |
| `season_watched` | `int` | DEFAULT `1` | Season saat ini yang sedang ditonton |
| `episodes_watched` | `int` | DEFAULT `0` | Jumlah episode yang sudah ditonton |
| `total_episodes` | `int` | DEFAULT `0` | Total episode seri tontonan |
| `created_at` | `timestamp` | - | Waktu ditambahkan |
| `updated_at` | `timestamp` | - | Waktu progres diperbarui |

---

## 📡 2. Dokumentasi Endpoint Go API Backend (`/api`)

Base URL Server VPS: `https://cinelog.dwikooo.cloud`

### A. Autentikasi (`/api/auth`)

#### 1. Registrasi Akun
- **Method**: `POST`
- **Endpoint**: `/api/auth/register`
- **Akses**: Publik
- **Request Body**:
  ```json
  {
    "username": "dwiko",
    "email": "dwiko@example.com",
    "password": "password123"
  }
  ```
- **Response Success (201)**:
  ```json
  {
    "message": "Registrasi berhasil",
    "user": { "id": 1, "username": "dwiko", "email": "dwiko@example.com" }
  }
  ```

#### 2. Login Akun
- **Method**: `POST`
- **Endpoint**: `/api/auth/login`
- **Akses**: Publik
- **Request Body**:
  ```json
  {
    "email": "dwiko@example.com",
    "password": "password123"
  }
  ```
- **Response Success (200)**:
  ```json
  {
    "message": "Login berhasil",
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6Ik..."
  }
  ```

---

### B. Catalog & Detail Media

#### 3. Cari Film & TV Shows
- **Method**: `GET`
- **Endpoint**: `/api/search`
- **Query Params**: `q=judul` & `type=all|movie|tv` (Default: `all`)
- **Akses**: Publik
- **Response Success (200)**:
  ```json
  {
    "success": true,
    "data": [
      {
        "id": 1396,
        "title": "Breaking Bad",
        "overview": "A high school chemistry teacher diagnosed with inoperable lung cancer...",
        "poster_path": "/zteEZp3Tycg30PoxVz6l77D9uT2.jpg",
        "release_date": "2008-01-20",
        "vote_average": 8.9,
        "media_type": "tv"
      }
    ]
  }
  ```

#### 4. Detail Lengkap Media (Sutradara, Cast, & Seasons)
- **Method**: `GET`
- **Endpoint**: `/api/detail`
- **Query Params**: `id=tmdbId` & `type=movie|tv`
- **Akses**: Publik
- **Response Success (200)**:
  ```json
  {
    "success": true,
    "data": {
      "id": 1396,
      "title": "Breaking Bad",
      "director": "Vince Gilligan",
      "cast": "Bryan Cranston, Aaron Paul, Anna Gunn, Dean Norris, Betsy Brandt",
      "total_seasons": 5,
      "total_episodes": 62,
      "media_status": "Ended",
      "seasons": [
        { "season_number": 1, "name": "Season 1", "episode_count": 7 },
        { "season_number": 2, "name": "Season 2", "episode_count": 13 },
        { "season_number": 3, "name": "Season 3", "episode_count": 13 },
        { "season_number": 4, "name": "Season 4", "episode_count": 13 },
        { "season_number": 5, "name": "Season 5", "episode_count": 16 }
      ]
    }
  }
  ```

#### 5. Daftar Episode Per Season (TV Shows)
- **Method**: `GET`
- **Endpoint**: `/api/tv/season`
- **Query Params**: `id=tmdbId` & `season=1`
- **Akses**: Publik
- **Response Success (200)**:
  ```json
  {
    "success": true,
    "data": [
      {
        "episode_number": 1,
        "name": "Pilot",
        "overview": "When an unassuming high school chemistry teacher...",
        "air_date": "2008-01-20",
        "still_path": "/9v86gL98g.jpg"
      }
    ]
  }
  ```

#### 6. Static Uploaded Image Serving
- **Method**: `GET`
- **Endpoint**: `/uploads/*` atau `/api/uploads/*`
- **Akses**: Publik
- **Deskripsi**: Menyajikan file poster & backdrop yang disimpan secara lokal di storage VPS (`./uploads/posters/...` & `./uploads/backdrops/...`).

---

### C. Watchlist Management (Protected JWT)
*Wajib menyertakan Header: `Authorization: Bearer <token_jwt>`*

#### 7. Profil User
- **Method**: `GET`
- **Endpoint**: `/api/user/profile`

#### 8. Ambil Watchlist User
- **Method**: `GET`
- **Endpoint**: `/api/user/watchlist`
- **Query Params**:
  - `status`: `all|watching|completed|plan_to_watch|on_hold|dropped`
  - `favorite`: `true`
  - `media_type`: `all|tv|movie`
- **Response Success (200)**:
  ```json
  {
    "success": true,
    "data": [
      {
        "id": 10,
        "status": "watching",
        "rating": 5.0,
        "favorite": true,
        "season_watched": 1,
        "episodes_watched": 5,
        "total_episodes": 62,
        "movie": {
          "title": "Breaking Bad",
          "director": "Vince Gilligan",
          "local_poster_path": "/uploads/posters/zteEZp3Tycg30PoxVz6l77D9uT2.jpg"
        }
      }
    ]
  }
  ```

#### 9. Tambah ke Watchlist (Auto Download Poster)
- **Method**: `POST`
- **Endpoint**: `/api/user/watchlist`
- **Request Body**:
  ```json
  {
    "tmdb_id": 1396,
    "media_type": "tv",
    "title": "Breaking Bad",
    "overview": "A high school chemistry teacher...",
    "poster_path": "/zteEZp3Tycg30PoxVz6l77D9uT2.jpg",
    "backdrop_path": "/tsRy63Mu5cu8etL1X7ZLyf7UP1M.jpg",
    "release_date": "2008-01-20",
    "vote_average": 8.9,
    "director": "Vince Gilligan",
    "cast": "Bryan Cranston, Aaron Paul",
    "status": "watching",
    "rating": 5.0,
    "favorite": true,
    "notes": "Serial terbaik!",
    "season_watched": 1,
    "episodes_watched": 1,
    "total_episodes": 62
  }
  ```

#### 10. Update Watchlist Item
- **Method**: `PUT`
- **Endpoint**: `/api/user/watchlist/:id`
- **Request Body**:
  ```json
  {
    "status": "watching",
    "rating": 4.5,
    "favorite": true,
    "notes": "Baru selesai Season 1!",
    "season_watched": 1,
    "episodes_watched": 7,
    "total_episodes": 62
  }
  ```

#### 11. Inkremen +1 Episode (TV Time Gesture)
- **Method**: `PUT`
- **Endpoint**: `/api/user/watchlist/:id/progress`
- **Deskripsi**: Menambah 1 episode ditonton (`episodes_watched += 1`). Otomatis mengubah status ke `"completed"` jika telah mencapai `total_episodes`.

#### 12. Set Spesifik Progres Episode & Season
- **Method**: `PUT`
- **Endpoint**: `/api/user/watchlist/:id/set-progress`
- **Request Body**:
  ```json
  {
    "season_watched": 2,
    "episodes_watched": 4
  }
  ```

#### 13. Hapus Item dari Watchlist
- **Method**: `DELETE`
- **Endpoint**: `/api/user/watchlist/:id`

#### 14. Cek Item di Watchlist
- **Method**: `GET`
- **Endpoint**: `/api/user/watchlist/check/:tmdbId?type=movie|tv`

---

## 💻 3. Modul Web App (Nuxt 3) & Endpoint Mapping

Path Folder: `/app`

| Modul / Page | File | Deskripsi Fitur | Endpoint API yang Dikonsumsi |
|---|---|---|---|
| **Search & Discovery** | `pages/index.vue` | - Pencarian film & TV series secara *live*<br>- Filter tipe media (Movies / TV Shows)<br>- Modal simpan tontonan dengan **Star Rating 1-5** | - `GET /api/search`<br>- `GET /api/detail`<br>- `POST /api/user/watchlist` |
| **Watchlist & Tracker** | `pages/watchlist.vue` | - Tab terpisah **TV Shows (Series)** & **Movies**<br>- Filter status (`Watching`, `Completed`, `Plan to Watch`, `Favorit`) <br>- Tracker TV Time (Progres bar % & tombol **+1 Eps**)<br>- **Modal Detail**: Penanda episode interaktif (**`+ Tonton`** / **`✓ Sudah`**) & Pemilih Multi-Season (Season 1..5) | - `GET /api/user/watchlist`<br>- `GET /api/detail`<br>- `GET /api/tv/season`<br>- `PUT /api/user/watchlist/:id/progress`<br>- `PUT /api/user/watchlist/:id/set-progress`<br>- `PUT /api/user/watchlist/:id`<br>- `DELETE /api/user/watchlist/:id` |
| **Login** | `pages/login.vue` | Form otentikasi login pengguna | - `POST /api/auth/login` |
| **Register** | `pages/register.vue` | Form registrasi akun pengguna | - `POST /api/auth/register` |
| **Auth Store** | `stores/auth.ts` | Manajemen state Pinia untuk menyimpan token JWT | LocalStorage & Pinia state |
| **API Helper** | `composables/useApi.ts` | Composables pembantu pemformatan URL API VPS | Melindungi dari rute *double slash* pada Nginx |

---

## 📱 4. Modul Mobile App (Flutter) & Endpoint Mapping

Path Folder: `/mobile`

| Modul / Screen | File Flutter | Deskripsi Fitur | Endpoint API yang Dikonsumsi |
|---|---|---|---|
| **Auth Screen** | `lib/screens/auth_screen.dart` | Tampilan login & registrasi dalam 1 layar tab | - `POST /api/auth/login`<br>- `POST /api/auth/register` |
| **Search Screen** | `lib/screens/search_screen.dart` | - Grid hasil pencarian TMDB<br>- Modal bottom sheet simpan ke watchlist<br>- Pemilih rating 5 bintang interaktif | - `GET /api/search`<br>- `GET /api/detail`<br>- `POST /api/user/watchlist` |
| **Watchlist Screen** | `lib/screens/watchlist_screen.dart` | - Tab Bar **TV Shows (Series)** vs **Movies**<br>- Filter chip status & favorit<br>- **Swipe Left Gesture / Tombol `+1 Eps`**: Langsung menambah episode ditonton<br>- Tap kartu untuk membuka Layar Detail | - `GET /api/user/watchlist`<br>- `PUT /api/user/watchlist/:id/progress`<br>- `PUT /api/user/watchlist/:id`<br>- `DELETE /api/user/watchlist/:id` |
| **Media Detail Screen** | `lib/screens/media_detail_screen.dart` | - Banner Backdrop & Poster<br>- Sutradara / Pembuat Series & Top 5 Cast<br>- Sinopsis cerita<br>- **Selector Chip Season (Season 1..5)**<br>- List Episode per Season | - `GET /api/detail`<br>- `GET /api/tv/season` |
| **API Service** | `lib/services/api_service.dart` | Kelas HTTP Client utama pengelola request ke backend VPS | Seluruh Endpoint API |

---

## 🛠️ Petunjuk Deployment Produksi (VPS)

### 1. Backend Go API (`/api`)
```bash
cd /home/lenovo/dev/cinelog/api
git pull origin main
go build -o cinelog-api main.go
sudo systemctl restart cinelog-api
```

### 2. Nuxt 3 Web App (`/app`)
```bash
cd /home/lenovo/dev/cinelog/app
NUXT_TELEMETRY_DISABLED=1 npx nuxt build
pm2 restart cinelog-web
```

### 3. Flutter Mobile App (`/mobile`)
```powershell
cd C:\Users\Lenovo\dev\cinelog\cinelog-mobile
flutter build apk --release
```
File APK rilis akan dihasilkan di `build/app/outputs/flutter-apk/app-release.apk`.
