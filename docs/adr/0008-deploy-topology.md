# ADR-0008 — Topologi deploy: Vercel, Render, Neon

- Status: Accepted (diperbarui ADR-0009: worker dan reminder dihapus)
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

Pemilik sudah memakai Vercel + Render + Neon untuk Jatahin dan memilih stack yang sama. Proyek solo; URL default dipakai dulu, custom domain ditunda.

## Keputusan

- **Web**: Vercel (Next.js), env `NEXT_PUBLIC_API_URL`.
- **API**: Render web service berbasis Docker (`api/Dockerfile`), health check `/healthz` dan `/readyz`.
- **Database**: Neon PostgreSQL; `DATABASE_URL` pooled untuk runtime, `MIGRATIONS_DATABASE_URL` direct untuk migrasi.
- Migrasi dijalankan saat startup (advisory lock mencegah dua instance) dan tersedia `cmd/migrate` untuk manual/CI.
- Secret hanya lewat env Render/Vercel/Neon; repo public tidak memuat `.env` atau token.
- Cookie lintas site: API di `*.onrender.com`, web di `*.vercel.app` adalah beda site; cookie sesi memakai `SameSite=None; Secure` di produksi dengan allowlist `ALLOWED_ORIGINS` + pemeriksaan Origin. Di lokal `SameSite=Lax` untuk `localhost`.
- Custom domain ditunda; bila ditambahkan nanti, `ALLOWED_ORIGINS`, cookie domain, dan `NEXT_PUBLIC_API_URL` diperbarui.

## Konsekuensi

- Dua pipeline deploy (Vercel Git integration, Render auto-deploy dari `main`).
- Render free dapat tidur; cold start memengaruhi demo.

## Alternatif ditolak

- Semua di Vercel (Go serverless): kurang cocok untuk koneksi pool Postgres dan scheduler; tidak sesuai pengalaman deploy pemilik.
