# Postman Collection

Import file berikut ke Postman:
- `postman/backend_management.collection.json`
- `postman/backend_management.environment.json`

## Urutan Pakai
1. Jalankan server aplikasi.
2. Pilih environment `Backend Management Local`.
3. Kirim request `Auth > Login`.
4. Token akan tersimpan otomatis ke variable koleksi `token`.
5. Gunakan request user, task, dan chatbot berikutnya.

## Contoh Login
- Method: `POST`
- URL: `{{baseUrl}}/api/auth/login`
- Body:
```json
{
  "email": "admin@example.com",
  "password": "password123"
}
```

## Contoh Chatbot
- Method: `POST`
- URL: `{{baseUrl}}/api/aichatbot/chat`
- Body:
```json
{
  "message": "Berapa total user dan task yang tersedia sekarang?"
}
```

## Catatan
- Endpoint CRUD user, task, dan chatbot saat ini tidak memerlukan JWT di backend, tetapi header `Authorization: Bearer {{token}}` sudah disiapkan di collection untuk kebutuhan pengembangan berikutnya.
- Jika port `8080` sedang dipakai, set `APP_PORT` ke port lain sebelum menjalankan server.
