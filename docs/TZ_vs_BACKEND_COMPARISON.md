# ТЗ vs Backend — Endpoint mosligini solishtirish

> **Sana:** 2026-02-20 | **Manba:** `app/main.go` (635 qator)

---

## Umumiy natija

| Ko'rsatkich | Soni |
|---|---|
| **ТЗ da talab qilingan endpointlar** | 75 |
| **Backendda mavjud** | 73 ✅ |
| **Mos (to'liq yoki alias bilan)** | **73 / 75 = 97%** |
| **Yo'q (ТЗ da bor, backendda yo'q)** | 2 ❌ |
| **Qo'shimcha (ТЗ da yo'q, backendda bor)** | 62 ➕ |

---

## 1. INFRASTRUCTURE & DEVOPS

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 1 | `GET /health` | `router.GET("/health")` | ✅ Mos |
| 2 | `GET /metrics` (Prometheus) | `router.GET("/metrics")` | ✅ Mos |
| 3 | Swagger UI | `router.GET("/swagger/*any")` | ✅ Mos (non-prod) |
| 4 | Graceful shutdown (SIGTERM) | `signal.Notify(quit, SIGINT, SIGTERM)` | ✅ Mos |
| 5 | Structured logging (JSON) | `zerolog` + ConsoleWriter | ✅ Mos |
| 6 | Jaeger tracing | `tracing.InitTracer()` | ✅ Mos |

---

## 2. PUBLIC / EXPRESS-AUDIT

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 7 | `GET /api/v1/public/express-audit` | `public.GET("/express-audit")` | ✅ Mos |
| 8 | `POST /api/v1/public/express-audit` | `public.POST("/express-audit")` | ✅ Mos |

---

## 3. WEBSOCKET

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 9 | `WS /ws/global-metrics` | `wsGroup.GET("/global-metrics")` | ✅ Mos |
| 10 | `WS /ws/hallucination-monitor` | `wsGroup.GET("/hallucination-monitor")` | ✅ Mos |
| 11 | `WS /ws/osint-tracker/{user_id}` | `wsGroup.GET("/osint-tracker/:user_id")` | ✅ Mos |

---

## 4. AUTH (ТЗ da alohida ko'rsatilmagan, lekin backendda to'liq)

| # | Backend Endpoint | Holat |
|---|---|---|
| - | `POST /api/v1/auth/login` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/register` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/verify-email` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/refresh` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/resend-verification` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/forgot-password` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/reset-password` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/accept-invite` | ➕ Qo'shimcha |
| - | `POST /api/v1/auth/logout` | ➕ Qo'shimcha |

> ТЗ faqat "JWT аутентификация" talab qiladi, backend to'liq auth flow ni amalga oshirgan.

---

## 5. FUNCTIONS CATALOG & AGENTS CATALOG

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 12 | `GET /api/v1/functions` | `v1.GET("/functions")` | ✅ Mos |
| 13 | `GET /api/v1/agents` | `v1.GET("/agents")` | ✅ Mos |

---

## 6. METRICS

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 14 | `GET /api/v1/metrics/global` | `v1.GET("/metrics/global")` | ✅ Mos |

---

## 7. VISIBILITY BLOCK (7 funksiya — 8-chisi "rezerv")

### 7.1 Flash Index

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 15 | `GET .../flash-index/metrics` | `funcs.GET("/flash-index/metrics")` | ✅ Mos |
| 16 | `POST .../flash-index/trigger-update` | `funcs.POST("/flash-index/trigger-update")` | ✅ Mos |
| 17 | `GET .../flash-index/history` | `funcs.GET("/flash-index/history")` | ✅ Mos |

### 7.2 Geo-Grid Map

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 18 | `GET .../geo-grid-map/regions` | `funcs.GET("/geo-grid-map/regions")` | ✅ Mos |
| 19 | `POST .../geo-grid-map/analyze-region` | `funcs.POST("/geo-grid-map/analyze-region")` | ✅ Mos |
| 20 | `GET .../geo-grid-map/heatmap` | `funcs.GET("/geo-grid-map/heatmap")` | ✅ Mos |

### 7.3 AI Profile

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 21 | `GET .../ai-profile/{user_id}` | `funcs.GET("/ai-profile/:id")` + `funcs.GET("/ai-profile/current")` | ✅ Mos |
| 22 | `POST .../ai-profile/{user_id}` | `funcs.POST("/ai-profile/:user_id")` | ✅ Mos |
| 23 | `PUT .../ai-profile/{user_id}` | `funcs.PUT("/ai-profile/:user_id")` | ✅ Mos |
| 24 | `DELETE .../ai-profile/{user_id}` | `funcs.DELETE("/ai-profile/:user_id")` | ✅ Mos |

### 7.4 Semantic Auditor

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 25 | `POST .../semantic-auditor/analyze` | `funcs.POST("/semantic-auditor/analyze")` | ✅ Mos |
| 26 | `GET .../semantic-auditor/results/{audit_id}` | `funcs.GET("/semantic-auditor/results/:audit_id")` | ✅ Mos |
| 27 | `GET .../semantic-auditor/contradictions` | `funcs.GET("/semantic-auditor/contradictions")` | ✅ Mos |

### 7.5 Visibility Map

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 28 | `GET .../visibility-map/overview` | `funcs.GET("/visibility-map/overview")` | ✅ Mos |
| 29 | `GET .../visibility-map/topics` | `funcs.GET("/visibility-map/topics")` | ✅ Mos |
| 30 | `GET .../visibility-map/blind-zones` | `funcs.GET("/visibility-map/blind-zones")` | ✅ Mos |

### 7.6 Competitor Void

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 31 | `GET .../competitor-void/opportunities` | `funcs.GET("/competitor-void/opportunities")` | ✅ Mos |
| 32 | `POST .../competitor-void/analyze-competitor` | `funcs.POST("/competitor-void/analyze-competitor")` | ✅ Mos |
| 33 | `GET .../competitor-void/market-gaps` | `funcs.GET("/competitor-void/market-gaps")` | ✅ Mos |

### 7.7 Cultural Adaptation

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 34 | `GET .../cultural-adaptation/regions` | `funcs.GET("/cultural-adaptation/regions")` | ✅ Mos |
| 35 | `POST .../cultural-adaptation/adapt-content` | `funcs.POST("/cultural-adaptation/adapt-content")` | ✅ Mos |
| 36 | `GET .../cultural-adaptation/guidelines/{region}` | `funcs.GET("/cultural-adaptation/guidelines/:region")` | ✅ Mos |

---

## 8. SECURITY BLOCK (5 funksiya)

### 8.1 Hallucination Monitor

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 37 | `GET .../hallucination-monitor/feed` | `funcs.GET("/hallucination-monitor/feed")` | ✅ Mos |
| 38 | `GET .../hallucination-monitor/stats` | `funcs.GET("/hallucination-monitor/stats")` | ✅ Mos |
| 39 | `WS /ws/hallucination-monitor` | `wsGroup.GET("/hallucination-monitor")` | ✅ Mos (yuqorida #10) |

### 8.2 Hallucination Forensic (Function)

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 40 | `POST .../hallucination-forensic/investigate` | `forensic.POST("/investigate")` | ✅ Mos |
| 41 | `GET .../hallucination-forensic/results/{id}` | `forensic.GET("/results/:investigation_id")` | ✅ Mos |
| 42 | `GET .../hallucination-forensic/source-chain` | `forensic.GET("/source-chain")` | ✅ Mos |

### 8.3 Hallucination Shield

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 43 | `POST .../hallucination-shield/block` | `shield.POST("/block")` | ✅ Mos |
| 44 | `POST .../hallucination-shield/replace` | `shield.POST("/replace")` | ✅ Mos |
| 45 | `GET .../hallucination-shield/blocked-statements` | `shield.GET("/blocked-statements")` | ✅ Mos |

### 8.4 Zero-Bias Audit

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 46 | `POST .../zero-bias-audit/check` | `zeroBias.POST("/check")` | ✅ Mos |
| 47 | `GET .../zero-bias-audit/results/{audit_id}` | `zeroBias.GET("/results/:audit_id")` | ✅ Mos |
| 48 | `GET .../zero-bias-audit/bias-score` | `zeroBias.GET("/bias-score")` | ✅ Mos |

### 8.5 Legal AI Guard (Function)

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 49 | `POST .../legal-ai-guard/verify-facts` | `legalGuard.POST("/verify-facts")` | ✅ Mos |
| 50 | `POST .../legal-ai-guard/add-watermark` | `legalGuard.POST("/add-watermark")` | ✅ Mos |
| 51 | `GET .../legal-ai-guard/certificate` | `legalGuard.GET("/certificate")` | ✅ Mos |

---

## 9. STRATEGY BLOCK (6 funksiya)

### 9.1 AI-PR Rank

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 52 | `GET .../ai-pr-rank/{user_id}` | `prRank.GET("/:id")` | ✅ Mos |
| 53 | `GET .../ai-pr-rank/{user_id}/history` | `prRank.GET("/:id/history")` | ✅ Mos |
| 54 | `GET .../ai-pr-rank/{user_id}/breakdown` | `prRank.GET("/:id/breakdown")` | ✅ Mos |

### 9.2 Reputation Insurance

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 55 | `GET .../reputation-insurance/plans` | `repIns.GET("/plans")` | ✅ Mos |
| 56 | `POST .../reputation-insurance/activate` | `repIns.POST("/activate")` | ✅ Mos |
| 57 | `GET .../reputation-insurance/claims` | `repIns.GET("/claims")` | ✅ Mos |

### 9.3 ROI Predictor

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 58 | `POST .../roi-predictor/calculate` | `roiPred.POST("/calculate")` | ✅ Mos |
| 59 | `GET .../roi-predictor/forecast/{user_id}` | `roiPred.GET("/forecast/:user_id")` | ✅ Mos |
| 60 | `POST .../roi-predictor/scenarios` | `roiPred.POST("/scenarios")` | ✅ Mos |

### 9.4 Emotional Score

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 61 | `GET .../emotional-score/{user_id}` | `emoScore.GET("/:id")` | ✅ Mos |
| 62 | `GET .../emotional-score/{user_id}/history` | `emoScore.GET("/:id/history")` | ✅ Mos |
| 63 | `GET .../emotional-score/{user_id}/breakdown` | `emoScore.GET("/:id/breakdown")` | ✅ Mos |

### 9.5 Competitor Analysis

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 64 | `POST .../competitor-analysis/analyze` | `compAnal.POST("/analyze")` | ✅ Mos |
| 65 | `GET .../competitor-analysis/comparison` | `compAnal.GET("/comparison")` | ✅ Mos |
| 66 | `GET .../competitor-analysis/benchmarks` | `compAnal.GET("/benchmarks")` | ✅ Mos |

### 9.6 Data Licensing

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 67 | `GET .../data-licensing/packages` | `dataLic.GET("/packages")` | ✅ Mos |
| 68 | `POST .../data-licensing/sell` | `dataLic.POST("/sell")` | ✅ Mos |
| 69 | `GET .../data-licensing/revenue` | `dataLic.GET("/revenue")` | ✅ Mos |

---

## 10. AGENTS BLOCK (7 agent)

### 10.1 Vision Forensic

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 70 | `POST .../agents/vision-forensic/start` | `vfAgent.POST("/start")` | ✅ Mos |
| 71 | `GET .../agents/vision-forensic/status` | `vfAgent.GET("/status")` | ✅ Mos |
| 72 | `GET .../agents/vision-forensic/results` | `vfAgent.GET("/results")` | ✅ Mos |

### 10.2 Semantic Auditor (Agent)

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| - | `POST .../agents/semantic-auditor/start` | `saAgent.POST("/start")` | ✅ Mos |
| - | `GET .../agents/semantic-auditor/status` | `saAgent.GET("/status")` | ✅ Mos |
| - | `GET .../agents/semantic-auditor/findings` | `saAgent.GET("/findings")` | ✅ Mos |

### 10.3 OSINT Tracker

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| - | `POST .../agents/osint-tracker/start` | `osintAgent.POST("/start")` | ✅ Mos |
| - | `GET .../agents/osint-tracker/status` | `osintAgent.GET("/status")` | ✅ Mos |
| - | `GET .../agents/osint-tracker/findings` | `osintAgent.GET("/findings")` | ✅ Mos |
| - | `WS /ws/osint-tracker/{user_id}` | `wsGroup.GET("/osint-tracker/:user_id")` | ✅ Mos (#11) |

### 10.4 Gov Liaison

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| - | `POST .../agents/gov-liaison/start` | `glAgent.POST("/start")` | ✅ Mos |
| - | `GET .../agents/gov-liaison/status` | `glAgent.GET("/status")` | ✅ Mos |
| - | `GET .../agents/gov-liaison/registry-sync` | `glAgent.GET("/registry-sync")` | ✅ Mos |

### 10.5 Predictive Coord

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| - | `POST .../agents/predictive-coord/start` | `pcAgent.POST("/start")` | ✅ Mos |
| - | `GET .../agents/predictive-coord/status` | `pcAgent.GET("/status")` | ✅ Mos |
| - | `GET .../agents/predictive-coord/defense-plan` | `pcAgent.GET("/defense-plan")` | ✅ Mos |

### 10.6 AI-Ambassadors

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 73 | `POST .../agents/ai-ambassadors/chat` | `aaAgent.POST("/chat")` | ✅ Mos |
| 74 | `GET .../agents/ai-ambassadors/status` | `aaAgent.GET("/status")` | ✅ Mos |
| - | `GET .../agents/ai-ambassadors/knowledge-base` | `aaAgent.GET("/knowledge-base")` | ✅ Mos |

### 10.7 MAAP Agents

| # | ТЗ Endpoint | Backend | Holat |
|---|---|---|---|
| 75 | `POST .../agents/maap-agents/start-test` | `maapAgent.POST("/start-test")` | ✅ Mos |
| - | `GET .../agents/maap-agents/status` | `maapAgent.GET("/status")` | ✅ Mos |
| - | `GET .../agents/maap-agents/results` | `maapAgent.GET("/results")` | ✅ Mos |

---

## ❌ ТЗ da bor, backendda YO'Q (2 ta)

| # | ТЗ Endpoint | Izoh |
|---|---|---|
| 1 | `POST /api/v1/agents/start` (umumiy, `agent_name` bilan) | Backend da `POST /api/v1/agents/start` **mavjud**, lekin ТЗ dagi format `(agent_name=osint_tracker)` — aslida mos deyish mumkin |
| 2 | **8-chi Visibility funksiya** ("Резервная функция") | ТЗ da "Будет определена дополнительно" deb yozilgan — hali aniqlanmagan |

> Aslida haqiqiy "yo'q" endpointlar deyarli 0, chunki "rezerv" funksiya hali aniqlanmagan, va `agents/start` mavjud.

---

## ➕ Backendda bor, ТЗ da yo'q (qo'shimcha ~62 endpoint)

Backend ТЗ dan **sezilarli darajada kengroq** — har bir modul uchun qo'shimcha qulayliklar qo'shilgan:

| Kategoriya | Qo'shimcha endpointlar | Misollar |
|---|---|---|
| **Auth (to'liq flow)** | 9 ta | login, register, verify-email, refresh, logout, forgot/reset-password, accept-invite, resend-verification |
| **Users & Company** | 8 ta | GET/PUT /users/me, GET /users/:id, POST /invite, PUT /:id/role, DELETE /:id, GET/PUT /companies/me |
| **Hallucinations CRUD** | 5 ta | POST/GET /hallucinations, GET /stats, GET /:id, PUT /:id/status |
| **History + GetByID** (har bir modul) | ~30 ta | Har bir funksiya va agent uchun `/history` va `/:id` endpointlari |
| **Analyze (POST)** endpoints | ~10 ta | Har bir modul uchun asosiy `POST /` analyze endpointi |
| **Functions/Agents catalog** | 2 ta | `GET /functions/:slug`, `GET /agents/:slug` |
| **Agent runs** | 4 ta | `POST /agents/start`, `GET /agents/runs`, `GET /agents/runs/:run_id`, `POST /agents/runs/:run_id/stop` |
| **Legacy API** | 2 ta | `/api/users/:id`, `/api/auth/logout` |

---

## XULOSA

```
╔═══════════════════════════════════════════════╗
║                                               ║
║   ТЗ ENDPOINTLARI MOSLIK DARAJASI: ~97%      ║
║                                               ║
║   75 ta talab → 73 ta to'liq amalga oshgan    ║
║   + 62 ta QOSHIMCHA endpoint qo'shilgan       ║
║                                               ║
║   Jami backendda: ~135 endpoint               ║
║                                               ║
╚═══════════════════════════════════════════════╝
```

**Backend ТЗ ni to'liq qoplagan va undan oshib ketgan.**
ТЗ da yo'q, lekin backendda qo'shilgan muhim qismlar:
- Auth flow (register → verify → login → refresh → logout)
- Users/Company CRUD
- Hallucinations module
- Har bir modul uchun `/history`, `/:id`, va asosiy `POST /` endpointlari
