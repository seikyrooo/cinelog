#!/bin/bash

# Berhenti otomatis jika ada perintah yang gagal
set -e

echo "🚀 Memulai proses update Cinelog Frontend (Nuxt)..."

# 1. Masuk ke direktori project
# Sesuaikan jalurnya jika berbeda
cd /home/ubuntu/cinelog-frontend
echo "📂 Direktori aktif: $(pwd)"

# 2. Tarik update terbaru dari Git
echo "📥 Mengambil kode terbaru dari Git..."
git pull origin main

# 3. Install dependensi dan membangun ulang proyek
echo "📦 Menginstal ulang dependensi..."
npm ci

echo "🔨 Membuat build untuk produksi..."
export NUXT_TELEMETRY_DISABLED=1
npm run build

if [ ! -f .output/server/index.mjs ]; then
  echo "❌ Build gagal: .output/server/index.mjs tidak ditemukan."
  exit 1
fi

# 4. Restart service di systemd
echo "🔄 Merestart service cinelog-app..."
if pm2 describe cinelog-app > /dev/null 2>&1; then
  pm2 restart cinelog-app --update-env
else
  pm2 start .output/server/index.mjs --name cinelog-app --update-env
fi

# 5. Tampilkan status service
echo "✅ Update berhasil! Status service saat ini:"
pm2 status cinelog-app
