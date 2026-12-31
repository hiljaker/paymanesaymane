# Deploy home server (`tabebuya`)

Stack self-hosted di server Ubuntu rumah (`ssh tabebuya`). ISP di balik CGNAT, jadi akses publik memakai **Cloudflare Tunnel** (outbound-only, tanpa buka port). Domain: `hzr.web.id` (Cloudflare). Tailscale hanya dipakai sebagai jalur privat CI deploy, bukan untuk trafik pengguna.

## Topologi

```text
internet
  └─ https://paymanesaymane.hzr.web.id  (Cloudflare edge, HTTPS otomatis)
       └─ Cloudflare Tunnel "tabebuya"  (container cloudflared, network backend)
            └─ Caddy :8088              (routing berdasarkan Host)
                 ├─ /api/*, /healthz, /readyz → pmsm-api:8080  (Go)
                 └─ lainnya                    → pmsm-web:3000  (Next.js standalone)
Postgres 18: container `postgres` di `/opt/stacks/postgres` (network `backend`)
Tailscale: GitHub Actions runner → SSH ke IP tailnet server (deploy saja)
```

`/metrics` sengaja tidak diekspos. Cookie produksi `Secure; SameSite=None`, jadi akses pengguna wajib lewat HTTPS (Cloudflare sudah HTTPS).

## File di server

```text
/opt/stacks/paymanesaymane/
  compose.yaml        # disalin dari deploy/home-server/app/compose.yaml
  .env                # PUBLIC_ORIGIN + env API (secret, chmod 600, tidak di-commit)
  src/                # checkout repo ini (git clone)
  deploy.sh -> src/deploy/home-server/deploy.sh
/opt/stacks/caddy/
  compose.yaml
  Caddyfile
/opt/stacks/cloudflared/
  compose.yaml
  .env                # TUNNEL_TOKEN (secret, chmod 600)
```

Catatan proxy:

- Properti `TRUSTED_PROXIES` di `.env` API harus memuat subnet network `backend` (saat ini `172.19.0.0/16`).
- `trusted_proxies` di Caddyfile memuat `127.0.0.1 172.19.0.0/16` agar `client_ip` diambil dari `X-Forwarded-For` Cloudflare (cloudflared berjalan sebagai container di subnet itu). Tanpa ini semua klien terbaca sebagai IP cloudflared dan rate limit auth jadi global.

## Menambah aplikasi lain

1. Tambah block host di Caddyfile, mis. `http://app2.hzr.web.id:8088 { ... }`.
2. Di Cloudflare dashboard: Tunnels → `tabebuya` → Add route → Published application, subdomain `app2`, service `http://caddy:8088`. Caddy yang membedakan app berdasarkan header `Host`.

## Cloudflare Tunnel

- Tunnel `tabebuya` (ID `fffbd449-de5a-439f-828a-3df4a710cf47`), dikelola dari dashboard (remote config), token disimpan di `/opt/stacks/cloudflared/.env`.
- Public hostname `paymanesaymane.hzr.web.id` → `http://caddy:8088`; Cloudflare otomatis membuat CNAME proxied ke `fffbd449-de5a-439f-828a-3df4a710cf47.cfargotunnel.com`.
- Cek koneksi: `docker logs cloudflared` atau dashboard Tunnels (status Healthy).

## Deploy otomatis

`.github/workflows/deploy.yml` jalan setelah workflow `CI` sukses untuk push ke `main` (atau `workflow_dispatch`):

1. GitHub-hosted runner join tailnet memakai secret `TS_AUTHKEY`.
2. SSH ke `TS_SERVER_IP` (IP Tailscale server) memakai secret `TS_DEPLOY_SSH_KEY`.
3. `~/.ssh/authorized_keys` server membatasi key itu dengan forced command `deploy.sh` (tanpa shell/PTY/forwarding).
4. `deploy.sh`: `git fetch/reset --hard origin/main` di `src/`, salin compose, `docker compose build`, `up -d --wait`, prune image dangling.

Secret/variable GitHub yang dibutuhkan:

- `TS_AUTHKEY` — auth key Tailscale (reusable + ephemeral; regenerate bila kedaluwarsa).
- `TS_DEPLOY_SSH_KEY` — private key deploy (public key di `~/.ssh/authorized_keys` server dengan `command=...`).
- variable `TS_SERVER_IP` — IP Tailscale `tabebuya` (`tailscale ip -4`).

Deploy manual di server (tetap sync ke `origin/main`):

```bash
/opt/stacks/paymanesaymane/src/deploy/home-server/deploy.sh
```

## Setup sekali (sudah dilakukan)

- `sudo usermod -aG docker hiljaker`, install Tailscale, `sudo tailscale up`.
- Domain `hzr.web.id` nameserver di Cloudflare; Zero Trust Free aktif.
- Tunnel `tabebuya` + public hostname `paymanesaymane.hzr.web.id` → `http://caddy:8088`; token di `/opt/stacks/cloudflared/.env`; `docker compose up -d` di `/opt/stacks/cloudflared`.
- Role + database `paymanesaymane` di container `postgres` bersama; migrasi otomatis saat API start (`AUTO_MIGRATE=true`).
- `/opt/stacks/caddy` dijalankan dengan `docker compose up -d` (recreate container bila `Caddyfile` diganti).

## Operasi

```bash
cd /opt/stacks/paymanesaymane
docker compose ps
docker compose logs -f api web
docker compose restart web
docker ps --filter name=cloudflared --format '{{.Names}} {{.Status}}'
docker logs cloudflared --tail 20
docker exec postgres psql -U paymanesaymane -d paymanesaymane
```
