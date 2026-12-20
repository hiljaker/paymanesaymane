# ADR-0003 — Sesi opaque, Argon2id, dan proteksi CSRF

- Status: Accepted
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

Produk web-only dengan cookie; tidak ada mobile yang membutuhkan token bearer. Jatahin menyimpan token di `localStorage` dengan risiko XSS yang diterima secara sadar. Rebuild harus lebih aman secara default.

## Keputusan

- Kata sandi di-hash dengan **Argon2id** (`golang.org/x/crypto/argon2`) memakai parameter minimum OWASP: memori 19 MiB, `t=2`, `p=1`, salt acak 16 byte, key 32 byte; format hash menyertakan parameter untuk upgrade.
- Sesi opaque: token acak ≥ 32 byte (base64url), hanya HMAC-SHA256(token, `SESSION_SECRET`) yang disimpan di DB (`sessions`), TTL `SESSION_TTL` (default 30 hari), dicabut saat logout/ganti/reset password. Cookie `pmsm_session`: `HttpOnly`, `Secure` di produksi, `Path=/`; `SameSite=Lax` untuk same-site lokal, `SameSite=None; Secure` untuk web dan API lintas site di produksi (ADR-0008); rotasi saat login.
- Mutasi cookie-authenticated wajib lolos pemeriksaan `Origin`/`Sec-Fetch-Site` dan CSRF token double-submit untuk form/aksi sensitif.
- Reset password memakai token sekali pakai ber-TTL yang disimpan sebagai hash; respons request selalu generik.
- Tidak ada JWT/refresh token.

## Konsekuensi

- JavaScript frontend tidak dapat membaca token; tidak ada token di `localStorage`.
- Setiap request terautentikasi melakukan lookup session (indexed); dapat di-cache pendek bila perlu.
- `SameSite=None` di produksi mewajibkan `Secure`, allowlist origin ketat, dan pemeriksaan Origin/CSRF; detail di ADR-0008.

## Alternatif ditolak

- JWT di `localStorage`: rentan XSS, pencabutan sulit.
- OAuth pihak ketiga: menambah dependency/credential dan tidak diperlukan untuk v1.
