# Tedoo.ai — Backend

**Tedoo.ai** — brendlarning generativ AI (ChatGPT, Claude, Gemini) tizimlaridagi ko'rinishini, obro'sini boshqarish va gallyutsinatsiyalardan himoya qilish platformasi.

**Stack:** Go 1.24 · Gin · PostgreSQL · Redis · JWT · Docker
**Arxitektura:** Monolith + Clean Architecture
**Faza:** 4.0 Global Positioning — Faza A

---

## Mundarija

1. [Texnologiyalar](#1-texnologiyalar)
2. [Loyiha tuzilmasi](#2-loyiha-tuzilmasi)
3. [Uchta texnologiya yadrosi](#3-uchta-texnologiya-yadrosi)
4. [Tizim komponentlari](#4-tizim-komponentlari)
5. [Ma'lumotlar bazasi sxemasi](#5-malumotlar-bazasi-sxemasi)
6. [Rollar va obunalar](#6-rollar-va-obunalar)
7. [Biznes jarayonlar](#7-biznes-jarayonlar)
8. [API endpointlar — to'liq ro'yxat](#8-api-endpointlar--toliq-royxat)
9. [Rivojlantirish bosqichlari](#9-rivojlantirish-bosqichlari)
10. [Ishga tushirish](#10-ishga-tushirish)
11. [Portlar va middleware](#11-portlar-va-middleware)

---

## 1. Texnologiyalar

| Texnologiya | Versiya | Maqsad |
|---|---|---|
| Go | 1.24 | Asosiy til |
| Gin | v1.10 | HTTP framework |
| PostgreSQL | 16 + pgvector | Asosiy DB |
| Redis | alpine | Kesh + token blacklist + real-time state |
| JWT | golang-jwt/v5 | Access + Refresh token |
| Brevo | v1.1.3 | Email (OTP, invite) |
| Viper | v1.21 | Konfiguratsiya (.env) |
| Zerolog | v1.34 | Structured JSON logging |
| Swagger | swaggo/swag | API dokumentatsiya (auto-gen) |
| Docker Compose | 3.8 | Konteyner boshqaruvi |
| Prometheus | latest | Metrikalar |
| Jaeger | latest | Distributed tracing |
| golang-migrate | latest | DB migratsiyalar |

---

## 2. Loyiha tuzilmasi

```
aeo-backend/
├── app/
│   └── main.go                  # Server, DI, router
├── config/
│   └── config.go                # .env + Viper
├── domain/                      # Interfacelar + entitylar (toza biznes qatlami)
│   ├── agent/
│   ├── audit/
│   ├── auth/
│   ├── company/
│   ├── function/
│   ├── response/
│   ├── user/
│   └── errors.go
├── internal/
│   ├── repository/              # PostgreSQL implementatsiyalari
│   ├── rest/                    # HTTP handlerlar
│   │   └── middleware/          # CORS, JWT, RBAC, RateLimit
│   └── workers/                 # Background jobs (agent tasks, monitoring)
├── service/                     # Biznes logika
│   ├── auth/
│   ├── audit/
│   ├── ml/                      # ML service (hozircha mock)
│   └── user/
├── pkg/
│   ├── cache/                   # Redis client
│   ├── email/                   # Brevo sender
│   ├── security/                # Parol hash, OTP
│   ├── token/                   # JWT manager
│   └── util/
├── migrations/                  # SQL up/down fayllar
├── docs/                        # Swagger (auto-generated)
├── docker-compose.yaml
├── Dockerfile
├── Makefile
└── go.mod
```

**So'rov oqimi:**
```
HTTP → CORS → RateLimit → JWT → RBAC → Handler → Service → Repository → PostgreSQL
                                                      ↕
                                                Redis Cache
```

---

## 3. Uchta texnologiya yadrosi

| Yadro | To'liq nomi | Vazifa |
|---|---|---|
| **AEO** | Audio Engine Optimization | Siri, Alexa uchun brendni optimallashtirish |
| **GEO** | Generative Engine Optimization | ChatGPT, Claude, Gemini'da to'g'ri taqdimot |
| **DVI** | Dynamic Vector Injection | Foydalanuvchi so'roviga dinamik moslashuv |

Uchala yadro `audit_results` jadvalidagi `aeo_score`, `geo_score`, `dvi_score` orqali o'lchanadi.

---

## 4. Tizim komponentlari

### 4 ta strategik blok

| Blok | Funksiyalar soni | Maqsad |
|---|---|---|
| **Visibility Block** | 8 | Brendni AI javoblarida ko'rish va boshqarish |
| **Security Block** | 5 | Gallyutsinatsiya va dezinformatsiyadan himoya |
| **Strategy Block** | 6 | Strategik va moliyaviy tahlil |
| **Agents Block** | 7 | Avtonom agentlar boshqaruvi |

### 3 ta modul (sahifalar)

| Modul | Maqsad | Asosiy API |
|---|---|---|
| **Front-Gateway** | Tezkor audit, liderlarni jalb qilish | `GET /api/v1/public/express-audit`, `WS /ws/global-metrics` |
| **AI Ecosystem** | 24 funksiya + 7 agent interaktiv ko'rsatish | `GET /api/v1/functions`, `GET /api/v1/agents` |
| **Hallucination Control Center** | Brendni AI salbiy ta'siridan himoya qilish | `WS /ws/hallucination-monitor`, Shield, Forensic |

### Jami komponentlar: 28

- **24 funksiya** (8 Visibility + 5 Security + 6 Strategy + 5 reserve)
- **7 asosiy agent** (Vision Forensic, Semantic Auditor, OSINT Tracker, Gov Liaison, Predictive Coord, AI-Ambassadors, MAAP Agents)
- **2 ixtisoslashgan agent** (Hallucination Forensic Agent, Legal AI Guard Agent)

---

## 5. Ma'lumotlar bazasi sxemasi

### Hozir mavjud ✅

#### `companies`
```sql
id                UUID PRIMARY KEY
name              VARCHAR(255) NOT NULL
subscription_plan VARCHAR(50)              -- free | pro | enterprise
domain            VARCHAR(255)             -- ← qo'shiladi (migration 003)
created_at        TIMESTAMP DEFAULT NOW()
updated_at        TIMESTAMP                -- ← qo'shiladi (migration 003)
```

#### `users`
```sql
id            UUID PRIMARY KEY
company_id    UUID REFERENCES companies(id) ON DELETE CASCADE
email         VARCHAR(255) UNIQUE NOT NULL
password_hash TEXT NOT NULL
role          VARCHAR(50) CHECK (role IN ('super_admin','company_owner','company_manager','analyst'))
is_active     BOOLEAN DEFAULT true
ai_pr_rank    INT DEFAULT 0               -- ← qo'shiladi (migration 003), 0–100
created_at    TIMESTAMP DEFAULT NOW()
updated_at    TIMESTAMP DEFAULT NOW()
```

#### `refresh_tokens`
```sql
id         UUID PRIMARY KEY
user_id    UUID REFERENCES users(id) ON DELETE CASCADE
token_hash TEXT NOT NULL
expires_at TIMESTAMP NOT NULL
created_at TIMESTAMP DEFAULT NOW()
```

#### `audit_results`
```sql
id         UUID PRIMARY KEY DEFAULT gen_random_uuid()
user_id    UUID REFERENCES users(id)     -- ← qo'shiladi (migration 003)
brand_url  VARCHAR(255) NOT NULL
aeo_score  INT NOT NULL
geo_score  INT NOT NULL
dvi_score  INT NOT NULL
blind_spots JSONB
created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
```

---

### Qo'shilishi kerak 🔲 (migration 004+)

#### `functions` — 24 ta platforma funksiyasi
```sql
id          SERIAL PRIMARY KEY
slug        VARCHAR(100) UNIQUE NOT NULL
            -- flash-index | geo-grid-map | ai-profile | semantic-auditor
            -- visibility-map | competitor-void | cultural-adaptation
            -- hallucination-monitor | hallucination-forensic | hallucination-shield
            -- zero-bias-audit | legal-ai-guard
            -- ai-pr-rank | reputation-insurance | roi-predictor
            -- emotional-score | competitor-analysis | data-licensing
name        VARCHAR(255) NOT NULL
block       VARCHAR(50) NOT NULL         -- visibility | security | strategy | agents
description TEXT
icon_url    VARCHAR(255)
hover_state VARCHAR(255)                 -- hover uchun 2 so'zlik matn
is_active   BOOLEAN DEFAULT true
sort_order  INT DEFAULT 0
created_at  TIMESTAMP DEFAULT NOW()
```

#### `agents` — 9 ta agent (7 asosiy + 2 ixtisoslashgan)
```sql
id              SERIAL PRIMARY KEY
slug            VARCHAR(100) UNIQUE NOT NULL
                -- vision-forensic | semantic-auditor | osint-tracker
                -- gov-liaison | predictive-coord | ai-ambassadors | maap-agents
                -- hallucination-forensic | legal-ai-guard
name            VARCHAR(255) NOT NULL
description     TEXT
specialization  VARCHAR(255)
icon_url        VARCHAR(255)
agent_type      VARCHAR(50) DEFAULT 'main'  -- main | specialized
status          VARCHAR(50) DEFAULT 'inactive'  -- active | inactive | running
created_at      TIMESTAMP DEFAULT NOW()
```

#### `agent_runs` — agentlarning bajarish jurnali
```sql
id          UUID PRIMARY KEY DEFAULT gen_random_uuid()
agent_id    INT REFERENCES agents(id)
user_id     UUID REFERENCES users(id)
company_id  UUID REFERENCES companies(id)
status      VARCHAR(50) DEFAULT 'pending'  -- pending | running | done | failed
input       JSONB                           -- kirish parametrlari
result      JSONB                           -- bajarish natijalari
log         TEXT                            -- amal jurnali
started_at  TIMESTAMP
finished_at TIMESTAMP
created_at  TIMESTAMP DEFAULT NOW()
```

#### `hallucinations` — gallyutsinatsiya intsidentlari
```sql
id                  SERIAL PRIMARY KEY
company_id          UUID REFERENCES companies(id)
source_model        VARCHAR(255) NOT NULL   -- gpt-4o | claude-3 | gemini-pro
false_statement     TEXT NOT NULL
detected_at         TIMESTAMP NOT NULL
blocked_by_agent_id INT REFERENCES agents(id)
source_analysis     TEXT
verified_fact       TEXT
is_blocked          BOOLEAN DEFAULT false
created_at          TIMESTAMP DEFAULT NOW()
```

#### `knowledge_graph` — tekshirilgan faktlar bazasi
```sql
id               SERIAL PRIMARY KEY
company_id       UUID REFERENCES companies(id)
entity_name      VARCHAR(255) NOT NULL
verified_facts   JSONB NOT NULL
sources          JSONB
confidence_level FLOAT DEFAULT 0.0        -- 0.0 – 1.0
updated_at       TIMESTAMP DEFAULT NOW()
```

---

### Jadvalar munosabati

```
companies ──< users ──< refresh_tokens
     │           └──< audit_results
     │
     ├──< agent_runs
     ├──< hallucinations
     └──< knowledge_graph

agents ──< agent_runs
       └──< hallucinations (blocked_by_agent_id)
```

---

## 6. Rollar va obunalar

### Foydalanuvchi rollari

| Rol | Kim? | Huquqlar |
|---|---|---|
| `super_admin` | Tedoo.ai xodimi | Hamma narsaga kirish |
| `company_owner` | Klient kompaniya egasi | Kompaniyani to'liq boshqarish, jamoa taklif |
| `company_manager` | Kompaniya menejeri | Audit, agentlar, monitoring |
| `analyst` | Tahlilchi | Faqat o'qish (read-only) |

### Subscription rejalari

| Reja | Kirish darajasi |
|---|---|
| `free` | Faqat express-audit |
| `pro` | To'liq funksiyalar, 3 jamoa a'zosi |
| `enterprise` | Cheksiz, barcha agentlar + API kirish |

---

## 7. Biznes jarayonlar

### Express-Audit oqimi
```
User → GET /api/v1/public/express-audit?url=<brand_url>
     → Backend → ML Service (AEO, GEO, DVI hisoblash)
     → audit_results jadvaliga saqlash
     → JSON javob (scores + blind_spots)
     → Frontend: "15 daqiqada to'g'rilash" → Ro'yxatdan o'tish
```

### Gallyutsinatsiyani aniqlash oqimi (fon jarayon)
```
loop: Backend → LLM API (brend haqida so'rash)
           → Knowledge Graph (faktlarni tekshirish)
           → Gallyutsinatsiya topilsa:
               → Hallucination Shield bloklaydi
               → Hallucination Forensic manba tahlil qiladi
               → hallucinations jadvaliga yozadi
               → WS /ws/global-metrics yangilanadi
           → To'g'ri bo'lsa: o'tkazib yuboriladi
```

### Agent orkestratsiyasi oqimi
```
User → POST /api/v1/agents/{slug}/start
     → Agent Manager: agent_runs jadvaliga yozadi (status: pending)
     → Background worker: agentni bajaradi
     → agent_runs.result ga natija yozadi (status: done)
     → Frontend: jonli log ko'rsatadi
     → "Razvedkani ulash" → Tarif sahifasiga
```

---

## 8. API endpointlar — to'liq ro'yxat

### Infratuzilma

| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 1 | GET | `/health` | — | Server holati |
| 2 | GET | `/metrics` | — | Prometheus metrikalari |
| 3 | GET | `/swagger/*` | — | API dokumentatsiya |

---

### Auth

| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 4 | POST | `/api/v1/auth/register-company` | — | Kompaniya + owner ro'yxatdan o'tishi |
| 5 | POST | `/api/v1/auth/send-code` | — | Email tasdiqlash kodi |
| 6 | POST | `/api/v1/auth/login` | — | Kirish → access + refresh token |
| 7 | POST | `/api/v1/auth/refresh` | — | Access tokenni yangilash |
| 8 | POST | `/api/v1/auth/forgot-password` | — | Parol tiklash kodi |
| 9 | POST | `/api/v1/auth/reset-password` | — | Yangi parol o'rnatish |
| 10 | POST | `/api/auth/logout` | JWT | Chiqish (token blacklist) |

---

### Foydalanuvchilar

| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 11 | GET | `/api/users/:id` | JWT | Foydalanuvchi ma'lumoti |
| 12 | GET | `/api/v1/users` | JWT + owner | Kompaniya a'zolari ro'yxati |
| 13 | POST | `/api/v1/users/invite` | JWT + owner | Email taklif yuborish |
| 14 | PUT | `/api/v1/users/:id/role` | JWT + owner | Rol o'zgartirish |
| 15 | DELETE | `/api/v1/users/:id` | JWT + owner | Foydalanuvchini o'chirish |

---

### Umumiy (Modul 2 uchun)

| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 16 | GET | `/api/v1/functions` | — | Barcha 24 funksiya (blok, ikon, tavsif bilan) |
| 17 | GET | `/api/v1/agents` | — | Barcha 9 agent va ularning holati |
| 18 | GET | `/api/v1/metrics/global` | — | Global gallyutsinatsiyalar statistikasi |

---

### Ochiq (Modul 1 uchun)

| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 19 | GET | `/api/v1/public/express-audit` | — | Tezkor anonim audit (URL → AEO/GEO/DVI) |

---

### VISIBILITY BLOCK — 8 funksiya

#### 1. Flash Index
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 20 | GET | `/api/v1/functions/flash-index/metrics` | JWT | Yangilanish tezligi metrikalari |
| 21 | POST | `/api/v1/functions/flash-index/trigger-update` | JWT | Majburiy yangilash |
| 22 | GET | `/api/v1/functions/flash-index/history` | JWT | Yangilanishlar tarixi |

#### 2. Geo-Grid Map
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 23 | GET | `/api/v1/functions/geo-grid-map/regions` | JWT | Mintaqalar ko'rinish ma'lumotlari |
| 24 | POST | `/api/v1/functions/geo-grid-map/analyze-region` | JWT | Mintaqani tahlil qilish |
| 25 | GET | `/api/v1/functions/geo-grid-map/heatmap` | JWT | Issiqlik xaritasi |

#### 3. AI Profile
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 26 | GET | `/api/v1/functions/ai-profile/:user_id` | JWT | AI profil olish |
| 27 | POST | `/api/v1/functions/ai-profile/:user_id` | JWT | Profil yaratish |
| 28 | PUT | `/api/v1/functions/ai-profile/:user_id` | JWT | Profil yangilash |
| 29 | DELETE | `/api/v1/functions/ai-profile/:user_id` | JWT | Profil o'chirish |

#### 4. Semantic Auditor
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 30 | POST | `/api/v1/functions/semantic-auditor/analyze` | JWT | Semantik auditni boshlash |
| 31 | GET | `/api/v1/functions/semantic-auditor/results/:audit_id` | JWT | Audit natijalari |
| 32 | GET | `/api/v1/functions/semantic-auditor/contradictions` | JWT | Qarama-qarshiliklar |

#### 5. Visibility Map
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 33 | GET | `/api/v1/functions/visibility-map/overview` | JWT | Umumiy ko'rinish xaritasi |
| 34 | GET | `/api/v1/functions/visibility-map/topics` | JWT | Mavzular bo'yicha ko'rinish |
| 35 | GET | `/api/v1/functions/visibility-map/blind-zones` | JWT | Ko'r zonalar |

#### 6. Competitor Void
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 36 | GET | `/api/v1/functions/competitor-void/opportunities` | JWT | Egallash imkoniyatlari |
| 37 | POST | `/api/v1/functions/competitor-void/analyze-competitor` | JWT | Raqib tahlili |
| 38 | GET | `/api/v1/functions/competitor-void/market-gaps` | JWT | Bozor bo'shliqlari |

#### 7. Cultural Adaptation
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 39 | GET | `/api/v1/functions/cultural-adaptation/regions` | JWT | Qo'llab-quvvatlanadigan mintaqalar |
| 40 | POST | `/api/v1/functions/cultural-adaptation/adapt-content` | JWT | Kontentni moslashtirish |
| 41 | GET | `/api/v1/functions/cultural-adaptation/guidelines/:region` | JWT | Mintaqa ko'rsatmalari |

#### 8. (Zaxira funksiya — TBD)

---

### SECURITY BLOCK — 5 funksiya

#### 9. Hallucination Monitor
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 42 | GET | `/api/v1/functions/hallucination-monitor/feed` | JWT | Jonli hodisalar lentasi |
| 43 | GET | `/api/v1/functions/hallucination-monitor/stats` | JWT | Statistika |
| **WS1** | **WS** | **`/ws/hallucination-monitor`** | **JWT** | **Real vaqt monitoring** |

#### 10. Hallucination Forensic
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 44 | POST | `/api/v1/functions/hallucination-forensic/investigate` | JWT | Tekshiruv boshlash |
| 45 | GET | `/api/v1/functions/hallucination-forensic/results/:investigation_id` | JWT | Tekshiruv natijalari |
| 46 | GET | `/api/v1/functions/hallucination-forensic/source-chain` | JWT | Manbalar zanjiri |

#### 11. Hallucination Shield
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 47 | POST | `/api/v1/functions/hallucination-shield/block` | JWT | Noto'g'ri javobni bloklash |
| 48 | POST | `/api/v1/functions/hallucination-shield/replace` | JWT | To'g'ri fakt bilan almashtirish |
| 49 | GET | `/api/v1/functions/hallucination-shield/blocked-statements` | JWT | Bloklangan da'volar |

#### 12. Zero-Bias Audit
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 50 | POST | `/api/v1/functions/zero-bias-audit/check` | JWT | Tarafkashlik tekshiruvi |
| 51 | GET | `/api/v1/functions/zero-bias-audit/results/:audit_id` | JWT | Natijalar |
| 52 | GET | `/api/v1/functions/zero-bias-audit/bias-score` | JWT | Tarafkashlik bahosi |

#### 13. Legal AI Guard
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 53 | POST | `/api/v1/functions/legal-ai-guard/verify-facts` | JWT | Faktlarni tasdiqlash |
| 54 | POST | `/api/v1/functions/legal-ai-guard/add-watermark` | JWT | Raqamli suv belgisi |
| 55 | GET | `/api/v1/functions/legal-ai-guard/certificate` | JWT | Tasdiqlash sertifikati |

---

### STRATEGY BLOCK — 6 funksiya

#### 14. AI-PR Rank
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 56 | GET | `/api/v1/functions/ai-pr-rank/:user_id` | JWT | Joriy reyting |
| 57 | GET | `/api/v1/functions/ai-pr-rank/:user_id/history` | JWT | Reyting tarixi |
| 58 | GET | `/api/v1/functions/ai-pr-rank/:user_id/breakdown` | JWT | Reyting tarkibi |

#### 15. Reputation Insurance
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 59 | GET | `/api/v1/functions/reputation-insurance/plans` | JWT | Mavjud sug'urta rejalari |
| 60 | POST | `/api/v1/functions/reputation-insurance/activate` | JWT | Sug'urtani faollashtirish |
| 61 | GET | `/api/v1/functions/reputation-insurance/claims` | JWT | To'lovlar tarixi |

#### 16. ROI Predictor
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 62 | POST | `/api/v1/functions/roi-predictor/calculate` | JWT | ROI hisoblash |
| 63 | GET | `/api/v1/functions/roi-predictor/forecast/:user_id` | JWT | 12 oylik prognoz |
| 64 | POST | `/api/v1/functions/roi-predictor/scenarios` | JWT | Stsenariy tahlili |

#### 17. Emotional Score
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 65 | GET | `/api/v1/functions/emotional-score/:user_id` | JWT | Joriy hissiy reyting |
| 66 | GET | `/api/v1/functions/emotional-score/:user_id/history` | JWT | O'zgarish tarixi |
| 67 | GET | `/api/v1/functions/emotional-score/:user_id/breakdown` | JWT | Emotsiyalar tahlili |

#### 18. Competitor Analysis
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 68 | POST | `/api/v1/functions/competitor-analysis/analyze` | JWT | Raqib tahlili |
| 69 | GET | `/api/v1/functions/competitor-analysis/comparison` | JWT | Taqqoslash |
| 70 | GET | `/api/v1/functions/competitor-analysis/benchmarks` | JWT | Sanoat benchmarklari |

#### 19. Data Licensing
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 71 | GET | `/api/v1/functions/data-licensing/packages` | JWT | Ma'lumotlar to'plamlari |
| 72 | POST | `/api/v1/functions/data-licensing/sell` | JWT | Sotishga qo'yish |
| 73 | GET | `/api/v1/functions/data-licensing/revenue` | JWT | Daromad |

---

### AGENTS BLOCK — 7 asosiy agent

#### 20. Vision Forensic
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 74 | POST | `/api/v1/agents/vision-forensic/start` | JWT | Agentni ishga tushirish |
| 75 | GET | `/api/v1/agents/vision-forensic/status` | JWT | Agent holati |
| 76 | GET | `/api/v1/agents/vision-forensic/results` | JWT | Tahlil natijalari |

#### 21. Semantic Auditor (Agent)
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 77 | POST | `/api/v1/agents/semantic-auditor/start` | JWT | Agentni ishga tushirish |
| 78 | GET | `/api/v1/agents/semantic-auditor/status` | JWT | Agent holati |
| 79 | GET | `/api/v1/agents/semantic-auditor/findings` | JWT | Topilmalar |

#### 22. OSINT Tracker
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 80 | POST | `/api/v1/agents/osint-tracker/start` | JWT | Agentni ishga tushirish |
| 81 | GET | `/api/v1/agents/osint-tracker/status` | JWT | Agent holati |
| 82 | GET | `/api/v1/agents/osint-tracker/findings` | JWT | Topilgan eslatmalar |
| **WS2** | **WS** | **`/ws/osint-tracker/:user_id`** | **JWT** | **Real vaqt yangilanishlar** |

#### 23. Gov Liaison
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 83 | POST | `/api/v1/agents/gov-liaison/start` | JWT | Agentni ishga tushirish |
| 84 | GET | `/api/v1/agents/gov-liaison/status` | JWT | Agent holati |
| 85 | GET | `/api/v1/agents/gov-liaison/registry-sync` | JWT | Reyestr sinxronlashish holati |

#### 24. Predictive Coord
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 86 | POST | `/api/v1/agents/predictive-coord/start` | JWT | Agentni ishga tushirish |
| 87 | GET | `/api/v1/agents/predictive-coord/status` | JWT | Agent holati |
| 88 | GET | `/api/v1/agents/predictive-coord/defense-plan` | JWT | Himoya rejasi |

#### 25. AI-Ambassadors
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 89 | POST | `/api/v1/agents/ai-ambassadors/chat` | JWT | Virtual ekspertga xabar |
| 90 | GET | `/api/v1/agents/ai-ambassadors/status` | JWT | Agent holati |
| 91 | GET | `/api/v1/agents/ai-ambassadors/knowledge-base` | JWT | Bilimlar bazasi |

#### 26. MAAP Agents
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 92 | POST | `/api/v1/agents/maap-agents/start-test` | JWT | Stress-testni boshlash |
| 93 | GET | `/api/v1/agents/maap-agents/status` | JWT | Agent holati |
| 94 | GET | `/api/v1/agents/maap-agents/results` | JWT | Test natijalari |

---

### IXTISOSLASHGAN AGENTLAR — 2 ta qo'shimcha

#### 27. Hallucination Forensic (Agent)
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 95 | POST | `/api/v1/agents/hallucination-forensic/investigate` | JWT | Tekshiruvni boshlash |
| 96 | GET | `/api/v1/agents/hallucination-forensic/status` | JWT | Agent holati |
| 97 | GET | `/api/v1/agents/hallucination-forensic/report` | JWT | Tekshiruv hisoboti |

#### 28. Legal AI Guard (Agent)
| # | Method | Endpoint | Auth | Tavsif |
|---|---|---|---|---|
| 98 | POST | `/api/v1/agents/legal-ai-guard/verify` | JWT | Kontentni tasdiqlash |
| 99 | GET | `/api/v1/agents/legal-ai-guard/status` | JWT | Agent holati |
| 100 | GET | `/api/v1/agents/legal-ai-guard/certificates` | JWT | Sertifikatlar ro'yxati |

---

### WebSocket endpointlar — 3 ta

| # | Endpoint | Auth | Qaysi modul | Tavsif |
|---|---|---|---|---|
| **WS1** | `/ws/global-metrics` | **—** | Modul 1 (Front-Gateway) | Global gallyutsinatsiyalar soni — anonim, barcha uchun |
| **WS2** | `/ws/hallucination-monitor` | **JWT** | Modul 3 (Security) | Brend uchun real vaqt monitoring |
| **WS3** | `/ws/osint-tracker/:user_id` | **JWT** | Agents Block | OSINT topilmalari real vaqt |

---

### Jami endpoint statistikasi

| Tur | Soni |
|---|---|
| REST endpointlar | 100 |
| WebSocket | 3 |
| **Jami** | **103** |

---

## 9. Rivojlantirish bosqichlari

### Bosqich 1 — Asosiy infratuzilma ✅
- [x] Go loyiha tuzilmasi (Clean Architecture)
- [x] PostgreSQL + connection pool
- [x] `companies`, `users`, `refresh_tokens` jadvallari
- [x] JWT: access + refresh token
- [x] Auth: register-company, send-code, login, refresh, logout
- [x] Parol tiklash: forgot-password, reset-password
- [x] CORS, JWT, RBAC, RateLimit middleware
- [x] Jamoa: invite, role update, delete
- [x] Swagger + Docker Compose + Makefile

### Bosqich 2 — DB sxemasini TZ'ga moslashtirish 🔲
- [ ] `companies`: `domain`, `updated_at` qo'shish
- [ ] `users`: `ai_pr_rank INT DEFAULT 0` qo'shish
- [ ] `audit_results`: `user_id UUID` FK qo'shish
- [ ] `functions` jadvali + 24 funksiya seed data
- [ ] `agents` jadvali + 9 agent seed data
- [ ] `agent_runs` jadvali (bajarish jurnali)
- [ ] `hallucinations` jadvali
- [ ] `knowledge_graph` jadvali

### Bosqich 3 — Umumiy listlar + Express-Audit yaxshilash 🔲
- [ ] `GET /api/v1/functions` — 24 funksiya ro'yxati (blok bo'yicha)
- [ ] `GET /api/v1/agents` — 9 agent ro'yxati va holatlari
- [ ] `GET /api/v1/metrics/global` — global statistika
- [ ] Express-audit ga `user_id` bog'lash
- [ ] `blind_spots` ML javobidan to'ldirish
- [ ] `WS /ws/global-metrics` — real vaqt gallyutsinatsiyalar soni

### Bosqich 4 — Visibility Block (8 funksiya) 🔲
- [ ] Flash Index (metrics, trigger, history)
- [ ] Geo-Grid Map (regions, analyze, heatmap)
- [ ] AI Profile (CRUD)
- [ ] Semantic Auditor (analyze, results, contradictions)
- [ ] Visibility Map (overview, topics, blind-zones)
- [ ] Competitor Void (opportunities, analyze, market-gaps)
- [ ] Cultural Adaptation (regions, adapt, guidelines)

### Bosqich 5 — Security Block + WebSocket (5 funksiya) 🔲
- [ ] Hallucination Monitor: feed, stats + `WS /ws/hallucination-monitor`
- [ ] Hallucination Forensic: investigate, results, source-chain
- [ ] Hallucination Shield: block, replace, blocked-statements
- [ ] Zero-Bias Audit: check, results, bias-score
- [ ] Legal AI Guard: verify-facts, watermark, certificate
- [ ] Background worker: gallyutsinatsiya monitoring loop

### Bosqich 6 — Strategy Block (6 funksiya) 🔲
- [ ] AI-PR Rank (current, history, breakdown)
- [ ] Reputation Insurance (plans, activate, claims)
- [ ] ROI Predictor (calculate, forecast, scenarios)
- [ ] Emotional Score (current, history, breakdown)
- [ ] Competitor Analysis (analyze, comparison, benchmarks)
- [ ] Data Licensing (packages, sell, revenue)

### Bosqich 7 — Agents Block (9 agent) + WebSocket 🔲
- [ ] Vision Forensic agent (start, status, results)
- [ ] Semantic Auditor agent (start, status, findings)
- [ ] OSINT Tracker agent (start, status, findings) + `WS /ws/osint-tracker/:user_id`
- [ ] Gov Liaison agent (start, status, registry-sync)
- [ ] Predictive Coord agent (start, status, defense-plan)
- [ ] AI-Ambassadors agent (chat, status, knowledge-base)
- [ ] MAAP Agents (start-test, status, results)
- [ ] Hallucination Forensic agent (investigate, status, report)
- [ ] Legal AI Guard agent (verify, status, certificates)
- [ ] Agent Manager: async bajarish + `agent_runs` jurnali

### Bosqich 8 — Optimizatsiya va Monitoring 🔲
- [ ] Redis kesh: tez-tez so'raladigan endpointlar
- [ ] Prometheus metrikalari: `/metrics`
- [ ] Jaeger tracing: har bir so'rov kuzatiladi
- [ ] JSON structured logging (ELK Stack uchun)
- [ ] Graceful shutdown (SIGTERM)
- [ ] Rate limiting fine-tuning
- [ ] Indekslar: tez-tez qidiriluvchi ustunlar uchun

---

## 10. Ishga tushirish

### `.env` fayl

```env
APP_NAME=tedoo-ai
APP_PORT=8080
APP_ENV=development

POSTGRES_HOST=localhost
POSTGRES_PORT=5438
POSTGRES_USER=postgres
POSTGRES_PASSWORD=secret
POSTGRES_DB=clean_arch

REDIS_HOST=localhost
REDIS_PORT=6385
REDIS_PASSWORD=
REDIS_DB=0
REDIS_TTL=600s

JWT_SECRET_KEY=your-super-secret-jwt-key

BREVO_API_KEY=your-brevo-api-key
EMAIL_FROM=no-reply@tedoo.ai
```

### Buyruqlar

```bash
make up              # Docker: build + ishga tushirish
make migrate-up      # Migratsiyalarni bajarish
make logs            # Loglarni ko'rish
make down            # To'xtatish
make destroy         # Hamma narsani o'chirish (volume bilan)

make run             # Lokal ishga tushirish
make build           # Binary yaratish
make swag-init       # Swagger yangilash
make migrate-create  # Yangi migratsiya fayl yaratish
make lint            # Linter
```

---

## 11. Portlar va middleware

### Portlar

| Xizmat | Lokal | Konteyner |
|---|---|---|
| API | 8082 | 8080 |
| PostgreSQL | 5438 | 5432 |
| Redis | 6385 | 6379 |
| Prometheus | 9090 | 9090 |
| Jaeger UI | 16686 | 16686 |

### Middleware

| Middleware | Fayl | Vazifa |
|---|---|---|
| CORS | `cors.go` | Ruxsat etilgan originlar: `localhost:3000`, `localhost:5173` |
| JWT Auth | `jwt.go` | Bearer token tekshiruvi |
| RBAC | `rbac.go` | `RequireRole`, `RequireAnyRole` |
| Rate Limit | `rate_limit.go` | IP asosida cheklov |

```http
Authorization: Bearer <access_token>
```

**Swagger:** `http://localhost:8082/swagger/index.html`
# Tedoo.io
# Tedoo.io
