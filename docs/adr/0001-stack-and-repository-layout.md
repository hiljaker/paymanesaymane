# ADR-0001 — Stack dan layout repo

- Status: Accepted
- Tanggal: 2026-12-20
- Task: PMSM-11

## Konteks

PayManeSayMane adalah rebuild web-only dari Jatahin dengan target portofolio setara Forseti. Perlu stack yang menunjukkan backend correctness (domain murni, SQL eksplisit, test properti) sekaligus web app modern yang aksesibel. Proyek solo; kompleksitas operasional harus terkendali.

## Keputusan

- Monorepo: `api/` (Go module `github.com/hiljaker/paymanesaymane/api`), `web/` (Next.js App Router + TypeScript), `docs/`, `scripts/`.
- Backend: Go 1.27 + Gin; API adalah sumber kebenaran semua angka.
- Frontend: Next.js 16 + React 19 + TypeScript strict + TanStack Query + React Hook Form + Zod + Zustand untuk UI state; MUI dengan sistem visual The Sticker Ledger.
- Tanpa mobile native, tanpa microservices, tanpa RabbitMQ/S3.

## Konsekuensi

- Domain Go bisa diuji sebagai fungsi murni dengan `rapid`.
- Dua bahasa (Go, TypeScript) dijembatani kontrak OpenAPI; tipe TS digenerate.
- Deploy dua layanan (Vercel + Render) dan satu database (Neon).

## Alternatif ditolak

- Full-stack TypeScript: lebih cepat, tetapi tidak menunjukkan engine Go murni dan bertentangan dengan pilihan stack pemilik.
- Microservices: biaya operasional tidak sepadan untuk proyek solo.
