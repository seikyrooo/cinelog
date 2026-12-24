# Cinelog Mobile

Aplikasi Android Cinelog (Flutter): pencarian, library, progres episode, radar rilis, statistik, notifikasi, dan komunitas. Memakai API yang sama dengan web.

Alamat API bawaannya `https://cinelog.dwikooo.cloud/api`. Untuk API lain, isi `CINELOG_API` saat build atau run. Emulator Android yang terhubung ke API di komputer sendiri memakai `http://10.0.2.2:8000/api`.

```bash
flutter pub get
flutter run --dart-define=CINELOG_API=http://10.0.2.2:8000/api
flutter build apk --release   # hasil: build/app/outputs/flutter-apk/app-release.apk
```

Token login berlaku 72 jam dan diperbarui saat aplikasi dibuka. Kalau password diganti dari perangkat lain, aplikasi keluar sendiri dan meminta masuk lagi.
