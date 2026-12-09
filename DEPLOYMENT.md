# Deployment Guide for CineLog Version 1

This document outlines the steps and requirements to deploy the **CineLog** application, including environment setup, build processes, and deployment instructions for different components.

---

## 1. Environment Configuration

Ensure the following environment variables are configured:

### Backend (API)
- **Required Variables:**
  - `PORT`: The port for the API server (e.g., `3000`).
  - `DB_HOST`: Database host URL.
  - `DB_PORT`: Database port (Default: `5432`).
  - `DB_NAME`: Name of the database.
  - `DB_USER`: Database username.
  - `DB_PASSWORD`: Database password.
  - `JWT_SECRET`: Secret key for JSON Web Token (used for user authentication).

- **Optional Variables:**
  - `API_BASE_URL`: Base URL for the API (Default: `http://localhost:3000`).

### Frontend (Nuxt)
- **Required Variables:**
  - `NUXT_PUBLIC_API_BASE`: Base URL for the API server (e.g., `https://api.cinelog.example.com`).

- **Optional Variables:**
  - `PORT`: The port for the Nuxt application. Defaults to `3000`.

---

## 2. Backend Deployment

Follow these steps to deploy the Go-based backend API:

1. **Install Dependencies:**
   ```bash
   go mod download
   ```

2. **Apply Migrations (if available):**
   The current repository does not include `api/migrate.go`. Only run the migration command when that file exists:
   ```bash
   if [ -f migrate.go ]; then go run migrate.go; fi
   ```

3. **Run the Server:**
   - For local development:
     ```bash
     go run main.go
     ```
   - For production:
     ```bash
     go build -o cinelog-api main.go
     ./cinelog-api
     ```

4. **Verify Endpoint Accessibility:**
   Open your browser and navigate to `http://<domain>:<port>` to ensure the API is up and running.

---

## 3. Frontend Deployment

Steps to deploy the Nuxt-based frontend:

1. **Install Dependencies:**
   Navigate to the `app/` directory:
   ```bash
   cd app
   npm ci
   ```

2. **Build the Project:**
   Generate optimized production builds using:
   ```bash
   npm run build
   ```

3. **Start the Project:**
   - For development:
     ```bash
     npm run dev
     ```
   - For production, this Nuxt project does not currently define an `npm run start` script. Start the built Nitro server directly:
     ```bash
     node .output/server/index.mjs
     ```

4. **Host on a Server:**
   - Use a Node.js hosting platform to serve the application.
   - Example with Node.js PM2:
     ```bash
     pm2 start .output/server/index.mjs --name "cinelog-app"
     ```

   If the process already exists, restart it with updated environment variables:
   ```bash
   pm2 restart cinelog-app --update-env
   ```

---

## 4. Mobile Deployment

To deploy the Flutter mobile app for CineLog:

1. **Install Dependencies:**
   Navigate to the `mobile/` directory:
   ```bash
   cd mobile
   flutter pub get
   ```

2. **Build the App:**
   - For Android:
     ```bash
     flutter build apk
     ```
   - For iOS (on macOS):
     ```bash
     flutter build ipa
     ```

3. **Optional Customization:**
   Update internal configurations such as the API endpoint in `mobile/lib/services/api_service.dart`.

4. **Distribute the Build:**
   - Use Google Play Console for Android.
   - Use TestFlight/App Store for iOS.

---

## 5. Deployment Checklist

### Backend
- [ ] All environment variables are set.
- [ ] Database schema migrated.
- [ ] Backend binary built and running.

### Frontend
- [ ] Environment variables in `.env` file are correctly set.
- [ ] Production build created and hosted.

### Mobile
- [ ] API endpoint configured as required.
- [ ] Final builds generated and tested.
- [ ] Uploaded to respective app stores.

---

## 6. Post-Deployment Steps

- Verify the application across platforms to ensure all endpoints and features work as expected.
- Monitor logs and performance using tools like:
  - Backend logs (`tail -f /var/log/cinelog-api.log`).
  - Frontend errors (e.g., browser console).
  - Mobile logs (e.g., via debug build connected device).

Happy Deploying!