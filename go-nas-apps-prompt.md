# 🔹 Project Prompt: `go-nas-apps`  

## ✅ Overview  
A modern, lightweight NAS (Network Attached Storage) web system.  
- **Frontend:** Nuxt 3 (Vue), deployed on **Vercel**.  
- **Backend:** Go + Gin, running **locally** with PostgreSQL + disk.  
- **Bridge:** Secure tunnel (ngrok/Cloudflare) so Vercel FE can talk to local backend.  

---

## ⚙️ Tech Stack  

### Backend (Go)  
- Go 1.22+  
- Gin (REST) + CORS  
- pgx (PostgreSQL driver, no ORM)  
- JWT (golang-jwt v5)  
- gopsutil (system stats)  
- gin-contrib/pprof (profiling)  
- swaggo/swag + gin-swagger (API docs)  

### Database  
- PostgreSQL 14+  
- Schema: users, files, logs, roles  

### Frontend (Nuxt 3)  
- Vue 3 + Nuxt 3  
- Pinia (state)  
- TailwindCSS (UI)  
- Fetch/Axios (API)  
- Deployed on **Vercel**  

---

## 🚀 Deployment Strategy  

**Frontend (Vercel)**  
- Deploy Nuxt 3 → Vercel.  
- In Vercel settings:  
  - `NUXT_PUBLIC_API_BASE=https://<TUNNEL_DOMAIN>/api`  

**Backend (Local)**  
```bash
go run ./cmd/main.go  # runs at localhost:8080
```

**Tunnel**  
```bash
ngrok http 8080
# → https://<TUNNEL_DOMAIN>/ forwards to http://localhost:8080
```

**CORS Config**  
```go
corsCfg := cors.Config{
  AllowOrigins: []string{
    "https://<your-vercel-app>.vercel.app",
    "https://<TUNNEL_DOMAIN>",
  },
  AllowMethods: []string{"GET","POST","DELETE","OPTIONS"},
  AllowHeaders: []string{"Authorization","Content-Type"},
}
r.Use(cors.New(corsCfg))
```

**Architecture**  
```
Vercel (Nuxt3 FE) → HTTPS → Tunnel → Local Go (Gin API) → Disk + PostgreSQL
```

---

## 📂 Structure  

### Backend  
```
/go-nas-apps
├─ cmd/main.go
├─ internal/
│  ├─ api/          # handlers
│  ├─ auth/         # jwt, sessions
│  ├─ file/         # upload/download/delete
│  ├─ system/       # stats
│  ├─ db/           # pgx, migrations
│  ├─ middleware/   # cors, auth, logging
│  └─ config/       # env loader
├─ db/migrations/
├─ docs/            # swagger
├─ static/
└─ Makefile
```

### Frontend  
```
/frontend
├─ pages/
├─ components/
├─ store/
├─ plugins/ (axios/fetch)
├─ middleware/ (auth guards)
└─ nuxt.config.ts
```

---

## 🔐 Security & Ops  
- JWT HS256 (`Authorization: Bearer <token>`)  
- Path jail to `STORAGE_ROOT` (no `..`)  
- Limit file upload size, stream downloads  
- pprof + Swagger: only in `ENV=development`  
- Secrets in `.env` (not committed)  

---

## 🧪 Testing  

### Go  
- `testing` + `testify`  
- Coverage ≥ 80% for api, auth, file, system  
- `httptest` for handlers  

### Frontend  
- Vitest + Vue Test Utils (unit)  
- Playwright (e2e: auth, upload, download, delete)  

---

## 🛠️ Makefile  
```make
APP=go-nas-apps

run: 
	go run ./cmd/main.go
tunnel:
	ngrok http 8080
swagger:
	swag init -g cmd/main.go -o ./docs
pprof:
	go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30
test:
	go test -race -cover ./...
test-fe:
	cd frontend && pnpm i && pnpm test
e2e:
	cd frontend && pnpm e2e
```

---

## ✅ Acceptance Criteria (MVP)  
- User login/register (JWT)  
- Upload/download/delete/list files under `STORAGE_ROOT`  
- View disk/CPU/mem stats (via gopsutil)  
- Nuxt FE on Vercel can operate via tunnelled backend  
- Swagger + pprof enabled in dev  
- Unit tests + e2e tests pass  

---

## 📜 Cursor Rules (cursorrules.md)  
1. Use only Go + Gin + pgx, Nuxt3 + Pinia. No extra frameworks.  
2. Swagger + pprof allowed **only in dev**.  
3. API = REST under `/api`. Always context deadlines.  
4. Secure FS ops: no path traversal; jail to storage root.  
5. FE API calls must use single composable + runtime config.  
6. CORS: only Vercel + tunnel domains.  
7. Every handler/service requires unit tests.  
8. PR must regen Swagger if API changed.  
9. Secrets/config via `.env`, never in code.  
10. Keep README + .env.example updated.  
```