# Cinelog Mobile

Aplikasi Android Cinelog (Flutter): pencarian, library, progres episode, radar rilis, dan komunitas. Memakai API yang sama dengan web.

Alamat API ditulis di `baseUrl` pada `lib/services/api_service.dart`. Untuk emulator Android yang terhubung ke API di komputer sendiri, pakai `http://10.0.2.2:8000/api`.

```bash
flutter pub get
flutter run
flutter build apk --release   # hasil: build/app/outputs/flutter-apk/app-release.apk
```
