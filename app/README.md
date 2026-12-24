# Cinelog Web

Web Cinelog, Nuxt 3 dengan `ssr: false` dan Pinia. Token login disimpan di `localStorage` dan dihapus otomatis kalau API menolaknya.

```bash
cp .env.example .env   # NUXT_PUBLIC_API_BASE menunjuk ke API
npm ci
npm run dev
```

Build produksi: `npm run build`, lalu `node .output/server/index.mjs`. `NUXT_PUBLIC_API_BASE` juga bisa diganti saat server dijalankan, tanpa build ulang.
