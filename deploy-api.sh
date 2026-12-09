#!/bin/bash

# Berhenti otomatis jika ada perintah yang gagal
set -e

echo "🚀 Memulai proses update Cinelog API..."

# 1. Masuk ke direktori project
# Sesuaikan jalurnya jika berbeda
cd /home/ubuntu/cinelog-api
echo "📂 Direktori aktif: $(pwd)"

# 2. Tarik update terbaru dari Git
echo "📥 Mengambil kode terbaru dari Git..."
git pull origin main

# 3. Rapikan dependensi dan Build ulang aplikasi
echo "📦 Merapikan dependensi Go..."
go mod download

if [ -f migrate.go ]; then
  echo "🗄️ Menjalankan migrasi database..."
  go run migrate.go
else
  echo "ℹ️ File migrate.go tidak ditemukan, melewati proses migrasi."
fi

echo "🔨 Membangun ulang (build) aplikasi..."
go build -o cinelog-api main.go

# 4. Restart service di systemd
echo "🔄 Merestart service cinelog..."
sudo systemctl restart cinelog-api

# 5. Tampilkan status service
echo "✅ Update berhasil! Status service saat ini:"
sudo systemctl status cinelog-api --no-pager | head -n 10