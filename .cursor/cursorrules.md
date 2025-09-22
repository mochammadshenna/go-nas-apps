# 📜 Cursor Rules for `go-nas-apps`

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
