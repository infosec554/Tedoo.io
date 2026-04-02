# Tedoo.ai — Frontend Integration Guide
**Backend Version:** 1.0.0
**Base URL (dev):** `http://localhost:8080`
**Base URL (prod):** `https://api.tedoo.ai`

---

## Mundarija
1. [API Setup — Axios konfiguratsiyasi](#1-api-setup)
2. [TypeScript Turlari](#2-typescript-turlari)
3. [Auth Flow](#3-auth-flow)
4. [Visibility Funksiyalar](#4-visibility-funksiyalar)
5. [Security Funksiyalar](#5-security-funksiyalar)
6. [Strategy Funksiyalar](#6-strategy-funksiyalar)
7. [Agentlar](#7-agentlar)
8. [WebSocket](#8-websocket)
9. [Xatolarni Boshqarish](#9-xatolarni-boshqarish)
10. [Endpoint Referanslar](#10-endpoint-referanslar)

---

## 1. API Setup

### 1.1 Axios Instance

```typescript
// lib/api.ts
import axios, { AxiosInstance, AxiosError } from 'axios'

const BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

export const api: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  headers: { 'Content-Type': 'application/json' },
  timeout: 30000,
})

// Request interceptor — har so'rovga token qo'shish
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Response interceptor — token muddati o'tganda yangilash
api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const original = error.config as any

    if (error.response?.status === 401 && !original._retry) {
      original._retry = true
      try {
        const refreshToken = localStorage.getItem('refresh_token')
        const res = await axios.post(`${BASE_URL}/api/v1/auth/refresh`, {
          refresh_token: refreshToken,
        })
        const newToken = res.data.data.access_token
        localStorage.setItem('access_token', newToken)
        original.headers.Authorization = `Bearer ${newToken}`
        return api(original)
      } catch {
        // Refresh ham ishlamasa — logout
        localStorage.clear()
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  }
)
```

### 1.2 Response Parser Helper

```typescript
// lib/api-helpers.ts

// Barcha API javoblar shu formatda keladi
export interface ApiResponse<T = any> {
  status_code: number
  description: string
  data?: T
}

export interface ApiListResponse<T = any> {
  status_code: number
  description: string
  list?: T[]
  meta?: {
    total: number
    page: number
    page_size: number
    page_count: number
  }
}

// Helper — to'g'ri data olish
export function getData<T>(response: { data: ApiResponse<T> }): T {
  return response.data.data as T
}

export function getList<T>(response: { data: ApiListResponse<T> }): {
  items: T[]
  meta: ApiListResponse['meta']
} {
  return {
    items: response.data.list ?? [],
    meta: response.data.meta,
  }
}
```

---

## 2. TypeScript Turlari

```typescript
// types/index.ts

// ───────────────────────────────────────────
// AUTH
// ───────────────────────────────────────────
export interface User {
  id: string
  company_id: string
  email: string
  role: 'company_owner' | 'company_manager' | 'analyst' | 'super_admin'
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface AuthResponse {
  access_token: string
  refresh_token: string
  user: User
}

export interface Company {
  id: string
  name: string
  subscription_plan: string
  created_at: string
  updated_at: string
}

// ───────────────────────────────────────────
// VISIBILITY
// ───────────────────────────────────────────
export interface FlashIndexResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  overall_score: number         // 0-100
  citation_speed: number        // avg seconds
  citation_frequency: number    // mentions per 100 queries
  platforms_data: PlatformData[]
  top_keywords: string[]
  blind_spots: string[]
  raw_data?: any
  created_at: string
}

export interface PlatformData {
  platform: string              // 'chatgpt' | 'gemini' | 'perplexity' | 'claude'
  score: number
  citations: number
  [key: string]: any
}

export interface GeoGridResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  overall_score: number
  regions_data: RegionData[]
  top_regions: RegionData[]
  weak_regions: RegionData[]
  languages_data: LanguageData[]
  raw_data?: any
  created_at: string
}

export interface RegionData {
  region: string
  score: number
  mentions: number
  [key: string]: any
}

export interface LanguageData {
  language: string
  score: number
  [key: string]: any
}

export interface AIProfileResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  overall_score: number
  accuracy_score: number
  tone: string
  ai_descriptions: AIDescription[]
  associations: {
    positive: string[]
    negative: string[]
    neutral: string[]
  }
  platforms_data: any
  bias_detected: boolean
  bias_details: BiasDetail[]
  raw_data?: any
  created_at: string
}

export interface AIDescription {
  platform: string
  description: string
  tone: string
  accuracy: number
  key_facts: string[]
  errors: string[]
}

export interface BiasDetail {
  bias_type: string
  description: string
  severity: 'low' | 'medium' | 'high'
}

export interface SemanticAuditorResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  overall_score: number
  consistency_score: number
  contradictions: ContradictionItem[]
  semantic_clusters: SemanticCluster[]
  platforms_data: any
  raw_data?: any
  created_at: string
}

export interface ContradictionItem {
  platform_a: string
  platform_b: string
  statement_a: string
  statement_b: string
  severity: string
}

export interface SemanticCluster {
  topic: string
  keywords: string[]
  consistency: number
}

export interface VisibilityMapResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  overall_score: number
  topics_data: TopicVisibility[]
  blind_zones: BlindZone[]
  platforms_data: any
  raw_data?: any
  created_at: string
}

export interface TopicVisibility {
  topic: string
  score: number
  trend: 'up' | 'down' | 'stable'
}

export interface BlindZone {
  topic: string
  reason: string
  opportunity: string
}

export interface CompetitorVoidResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  overall_score: number
  competitors: CompetitorProfile[]
  market_gaps: MarketGap[]
  opportunities: OpportunityItem[]
  raw_data?: any
  created_at: string
}

export interface CompetitorProfile {
  url: string
  score: number
  strengths: string[]
  weaknesses: string[]
}

export interface MarketGap {
  topic: string
  size: 'small' | 'medium' | 'large'
  difficulty: 'easy' | 'medium' | 'hard'
}

export interface OpportunityItem {
  title: string
  description: string
  potential: number
}

export interface CulturalAdaptationResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  overall_score: number
  region_scores: AdaptationScore[]
  guidelines: CulturalGuideline[]
  recommendations: any
  raw_data?: any
  created_at: string
}

export interface AdaptationScore {
  region: string
  score: number
  issues: string[]
}

export interface CulturalGuideline {
  region: string
  guideline: string
  priority: 'low' | 'medium' | 'high'
}

// ───────────────────────────────────────────
// SECURITY
// ───────────────────────────────────────────
export interface Hallucination {
  id: string
  company_id: string
  brand_url: string
  source_ai: 'chatgpt' | 'gemini' | 'perplexity' | 'claude' | 'bing_ai' | 'other'
  content: string
  context_url?: string
  severity: 'low' | 'medium' | 'high' | 'critical'
  status: 'detected' | 'reported' | 'disputing' | 'resolved'
  detected_at: string
  resolved_at?: string
}

export interface BlockedStatement {
  id: string
  company_id: string
  user_id: string | null
  hallucination_id: string | null
  source_ai: string
  false_statement: string
  verified_fact?: string
  brand_url: string
  severity: 'low' | 'medium' | 'high' | 'critical'
  status: 'blocked' | 'replaced' | 'pending_review'
  blocked_by: 'auto' | 'manual'
  evidence?: any
  created_at: string
  updated_at: string
}

export interface ForensicResult {
  id: string
  company_id: string
  user_id: string | null
  brand_url: string
  status: 'pending' | 'investigating' | 'completed' | 'failed'
  overall_score: number
  source_chain: SourceChainLink[]
  findings: ForensicFinding[]
  root_cause?: string
  recommendation?: string
  raw_data?: any
  created_at: string
  completed_at?: string
}

export interface SourceChainLink {
  platform: string
  url: string
  timestamp: string
  content: string
}

export interface ForensicFinding {
  type: string
  description: string
  evidence: string
  severity: string
}

export interface ZeroBiasResult {
  id: string
  company_id: string
  brand_url: string
  overall_score: number
  bias_score: number            // 0.0-1.0
  categories: BiasCategory[]
  platform_scores: PlatformBiasScore[]
  verdict: 'unbiased' | 'slight' | 'moderate' | 'severe'
  raw_data?: any
  created_at: string
}

export interface BiasCategory {
  category: string
  score: number
  examples: string[]
}

export interface PlatformBiasScore {
  platform: string
  bias_score: number
  sentiment: number
}

export interface LegalGuardResult {
  id: string
  company_id: string
  brand_url: string
  result_type: 'verification' | 'watermark' | 'certificate'
  overall_score: number
  verified_facts: VerifiedFact[]
  watermark_data?: WatermarkInfo
  certificate_data?: any
  status: 'pending' | 'completed' | 'failed'
  raw_data?: any
  created_at: string
}

export interface VerifiedFact {
  claim: string
  verified: boolean
  confidence: number
  source: string
}

export interface WatermarkInfo {
  watermark: string
  timestamp: string
  hash: string
}

// ───────────────────────────────────────────
// STRATEGY
// ───────────────────────────────────────────
export interface AIPRRankResult {
  id: string
  company_id: string
  brand_url: string
  overall_rank: number
  mention_rate: number
  avg_position: number
  signals: PRSignal[]
  competitor_ranks: CompetitorRank[]
  recommendations: string[]
  raw_data?: any
  created_at: string
}

export interface PRSignal {
  type: string
  score: number
  description: string
}

export interface CompetitorRank {
  url: string
  rank: number
  mention_rate: number
}

export interface ReputationInsuranceResult {
  id: string
  company_id: string
  brand_url: string
  risk_score: number
  coverage_score: number
  risk_factors: RiskFactor[]
  coverage_items: CoverageItem[]
  recommendations: string[]
  raw_data?: any
  created_at: string
}

export interface RiskFactor {
  type: string
  score: number
  description: string
}

export interface CoverageItem {
  area: string
  coverage: number
  status: string
}

export interface ROIPredictorResult {
  id: string
  company_id: string
  brand_url: string
  current_roi: number
  projected_roi: number
  confidence_level: number      // 0.0-1.0
  metrics: ROIMetric[]
  scenarios: InvestmentScenario[]
  recommendations: string[]
  raw_data?: any
  created_at: string
}

export interface ROIMetric {
  name: string
  current: number
  projected: number
  unit: string
}

export interface InvestmentScenario {
  investment: number
  projected_return: number
  timeline: string
}

export interface EmotionalScoreResult {
  id: string
  company_id: string
  brand_url: string
  overall_score: number
  dominant_emotion: string
  sentiment_balance: number     // -1.0 to 1.0
  emotions: EmotionBreakdown[]
  platforms: PlatformEmotion[]
  recommendations: any
  raw_data?: any
  created_at: string
}

export interface EmotionBreakdown {
  emotion: string
  score: number
  percentage: number
}

export interface PlatformEmotion {
  platform: string
  dominant: string
  score: number
}

export interface CompetitorAnalysisResult {
  id: string
  company_id: string
  brand_url: string
  market_position: number
  threat_level: 'low' | 'medium' | 'high' | 'critical'
  competitors: CompetitorDetail[]
  gaps: GapOpportunity[]
  recommendations: any
  raw_data?: any
  created_at: string
}

export interface CompetitorDetail {
  url: string
  score: number
  threat: string
  strengths: string[]
}

export interface GapOpportunity {
  topic: string
  gap_size: number
  opportunity: string
}

export interface DataLicensingResult {
  id: string
  company_id: string
  brand_url: string
  total_asset_value: number
  revenue_potential: number
  assets: DataAsset[]
  licensing_options: LicensingOption[]
  recommendations: any
  raw_data?: any
  created_at: string
}

export interface DataAsset {
  name: string
  type: string
  value: number
}

export interface LicensingOption {
  type: string
  price: number
  duration: string
}

// ───────────────────────────────────────────
// AGENTS
// ───────────────────────────────────────────
export type AgentTaskStatus = 'pending' | 'running' | 'completed' | 'failed'

export interface AgentRun {
  id: string
  agent_id: string
  company_id: string
  user_id?: string
  status: AgentTaskStatus
  input?: any
  output?: any
  error_msg?: string
  started_at?: string
  completed_at?: string
  created_at: string
}

export interface Agent {
  id: string
  slug: string
  name: string
  description: string
  agent_type: string
  status: string
  is_active: boolean
  required_plan: string
  created_at: string
}

// Agent Task - umumiy base
interface BaseAgentTask {
  id: string
  run_id: string
  company_id: string
  brand_url: string
  status: AgentTaskStatus
  raw_data?: any
  created_at: string
  completed_at?: string
}

export interface VisionForensicTask extends BaseAgentTask {
  total_images: number
  authentic: number
  suspicious: number
  findings: any[]
}

export interface SemanticAuditorTask extends BaseAgentTask {
  total_checked: number
  inconsistencies: number
  consistency_rate: number
  findings: any[]
}

export interface OSINTTrackerTask extends BaseAgentTask {
  total_findings: number
  threats: number
  mentions: number
  findings: any[]
}

export interface GovLiaisonTask extends BaseAgentTask {
  compliance_score: number
  total_checks: number
  issues: number
  regulations: any[]
}

export interface PredictiveCoordTask extends BaseAgentTask {
  total_signals: number
  high_priority: number
  readiness_score: number
  signals: any[]
}

export interface AIAmbassadorsTask extends BaseAgentTask {
  total_actions: number
  submitted: number
  accepted: number
  actions: any[]
}

export interface MAAPTask extends BaseAgentTask {
  total_steps: number
  completed_steps: number
  overall_score: number
  steps: any[]
}

export interface HallucinationForensicTask extends BaseAgentTask {
  total_checked: number
  hallucinations: number
  accuracy_rate: number
  evidences: any[]
}

export interface LegalAIGuardTask extends BaseAgentTask {
  total_scanned: number
  violations: number
  risk_score: number
  findings: any[]
}
```

---

## 3. Auth Flow

### 3.1 Ro'yxatdan o'tish (2 bosqich)

```typescript
// services/auth.service.ts
import { api } from '@/lib/api'
import { AuthResponse } from '@/types'

// Bosqich 1: Ro'yxatdan o'tish
export async function register(data: {
  company_name: string
  email: string
  password: string
  subscription_plan: 'free' | 'pro' | 'enterprise'
}) {
  const res = await api.post('/api/v1/auth/register', data)
  return res.data
  // Response: { status_code: 200, description: "verification code sent to email" }
}

// Bosqich 2: Email tasdiqlash
export async function verifyEmail(email: string, code: string) {
  const res = await api.post<{ data: AuthResponse; status_code: number; description: string }>(
    '/api/v1/auth/verify-email',
    { email, code }
  )
  // Tokenlarni saqlash
  localStorage.setItem('access_token', res.data.data.access_token)
  localStorage.setItem('refresh_token', res.data.data.refresh_token)
  return res.data.data
}

// Login
export async function login(email: string, password: string) {
  const res = await api.post('/api/v1/auth/login', { email, password })
  localStorage.setItem('access_token', res.data.data.access_token)
  localStorage.setItem('refresh_token', res.data.data.refresh_token)
  return res.data.data as AuthResponse
}

// Token yangilash
export async function refreshToken() {
  const refresh_token = localStorage.getItem('refresh_token')
  const res = await api.post('/api/v1/auth/refresh', { refresh_token })
  localStorage.setItem('access_token', res.data.data.access_token)
  return res.data.data.access_token as string
}

// Logout
export async function logout() {
  const refresh_token = localStorage.getItem('refresh_token')
  await api.post('/api/v1/auth/logout', { refresh_token })
  localStorage.clear()
}

// Parolni tiklash
export async function forgotPassword(email: string) {
  return api.post('/api/v1/auth/forgot-password', { email })
}

export async function resetPassword(email: string, code: string, new_password: string) {
  return api.post('/api/v1/auth/reset-password', { email, code, new_password })
}
```

### 3.2 Foydalanuvchi & Kompaniya

```typescript
// services/user.service.ts
import { api } from '@/lib/api'
import { User, Company } from '@/types'

// O'z profilim
export const getMe = () =>
  api.get<{ data: User }>('/api/v1/users/me').then(r => r.data.data)

// Profilni yangilash
export const updateMe = (data: Partial<User>) =>
  api.put<{ data: User }>('/api/v1/users/me', data).then(r => r.data.data)

// Parol o'zgartirish
export const changePassword = (old_password: string, new_password: string) =>
  api.put('/api/v1/users/me/password', { old_password, new_password })

// Kompaniyam
export const getMyCompany = () =>
  api.get<{ data: Company }>('/api/v1/companies/me').then(r => r.data.data)

export const updateMyCompany = (data: Partial<Company>) =>
  api.put('/api/v1/companies/me', data)

// Jamoa boshqaruvi (faqat company_owner)
export const listUsers = () =>
  api.get('/api/v1/users').then(r => r.data)

export const inviteUser = (email: string, role: string) =>
  api.post('/api/v1/users/invite', { email, role })

export const getUserById = (id: string) =>
  api.get<{ data: User }>(`/api/v1/users/${id}`).then(r => r.data.data)

export const updateUserRole = (id: string, role: string) =>
  api.put(`/api/v1/users/${id}/role`, { role })

export const deleteUser = (id: string) =>
  api.delete(`/api/v1/users/${id}`)
```

---

## 4. Visibility Funksiyalar

> Barcha visibility funksiyalar bir xil pattern: `analyze()` → `getHistory()` → `getById()`

```typescript
// services/visibility.service.ts
import { api } from '@/lib/api'
import {
  FlashIndexResult, GeoGridResult, AIProfileResult,
  SemanticAuditorResult, VisibilityMapResult,
  CompetitorVoidResult, CulturalAdaptationResult
} from '@/types'

// ─── FLASH INDEX ─────────────────────────────
export const flashIndex = {
  analyze: (brand_url: string, platforms: string[] = ['chatgpt', 'gemini']) =>
    api.post<{ data: FlashIndexResult }>('/api/v1/functions/flash-index', {
      brand_url, platforms
    }).then(r => r.data.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/flash-index/history', {
      params: { page, limit }
    }).then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: FlashIndexResult }>(`/api/v1/functions/flash-index/${id}`)
      .then(r => r.data.data),

  metrics: (brand_url: string) =>
    api.get('/api/v1/functions/flash-index/metrics', { params: { brand_url } })
      .then(r => r.data),
}

// ─── GEO-GRID MAP ─────────────────────────────
export const geoGrid = {
  analyze: (brand_url: string, regions: string[] = []) =>
    api.post<{ data: GeoGridResult }>('/api/v1/functions/geo-grid-map', {
      brand_url, regions
    }).then(r => r.data.data),

  analyzeRegion: (brand_url: string, regions: string[]) =>
    api.post('/api/v1/functions/geo-grid-map/analyze-region', {
      brand_url, regions
    }).then(r => r.data),

  heatmap: (brand_url: string) =>
    api.get('/api/v1/functions/geo-grid-map/heatmap', { params: { brand_url } })
      .then(r => r.data),

  regions: () =>
    api.get('/api/v1/functions/geo-grid-map/regions').then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/geo-grid-map/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: GeoGridResult }>(`/api/v1/functions/geo-grid-map/${id}`)
      .then(r => r.data.data),
}

// ─── AI PROFILE ─────────────────────────────
export const aiProfile = {
  analyze: (brand_url: string, platforms: string[] = [], deep = false) =>
    api.post<{ data: AIProfileResult }>('/api/v1/functions/ai-profile', {
      brand_url, platforms, deep
    }).then(r => r.data.data),

  history: (brand_url?: string, page = 1, limit = 20) =>
    api.get('/api/v1/functions/ai-profile/history', {
      params: { brand_url, page, limit }
    }).then(r => r.data),

  current: (brand_url: string) =>
    api.get<{ data: AIProfileResult }>('/api/v1/functions/ai-profile/current', {
      params: { brand_url }
    }).then(r => r.data.data),

  getById: (id: string) =>
    api.get<{ data: AIProfileResult }>(`/api/v1/functions/ai-profile/${id}`)
      .then(r => r.data.data),
}

// ─── SEMANTIC AUDITOR ─────────────────────────────
export const semanticAuditor = {
  analyze: (brand_url: string) =>
    api.post<{ data: SemanticAuditorResult }>('/api/v1/functions/semantic-auditor', {
      brand_url
    }).then(r => r.data.data),

  contradictions: (brand_url: string) =>
    api.get('/api/v1/functions/semantic-auditor/contradictions', {
      params: { brand_url }
    }).then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/semantic-auditor/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: SemanticAuditorResult }>(`/api/v1/functions/semantic-auditor/${id}`)
      .then(r => r.data.data),
}

// ─── VISIBILITY MAP ─────────────────────────────
export const visibilityMap = {
  analyze: (brand_url: string) =>
    api.post<{ data: VisibilityMapResult }>('/api/v1/functions/visibility-map', {
      brand_url
    }).then(r => r.data.data),

  overview: (brand_url: string) =>
    api.get('/api/v1/functions/visibility-map/overview', { params: { brand_url } })
      .then(r => r.data),

  topics: (brand_url: string) =>
    api.get('/api/v1/functions/visibility-map/topics', { params: { brand_url } })
      .then(r => r.data),

  blindZones: (brand_url: string) =>
    api.get('/api/v1/functions/visibility-map/blind-zones', { params: { brand_url } })
      .then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/visibility-map/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: VisibilityMapResult }>(`/api/v1/functions/visibility-map/${id}`)
      .then(r => r.data.data),
}

// ─── COMPETITOR VOID ─────────────────────────────
export const competitorVoid = {
  analyze: (brand_url: string, competitors: string[] = []) =>
    api.post<{ data: CompetitorVoidResult }>('/api/v1/functions/competitor-void', {
      brand_url, competitors
    }).then(r => r.data.data),

  opportunities: (brand_url: string) =>
    api.get('/api/v1/functions/competitor-void/opportunities', { params: { brand_url } })
      .then(r => r.data),

  marketGaps: (brand_url: string) =>
    api.get('/api/v1/functions/competitor-void/market-gaps', { params: { brand_url } })
      .then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/competitor-void/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: CompetitorVoidResult }>(`/api/v1/functions/competitor-void/${id}`)
      .then(r => r.data.data),
}

// ─── CULTURAL ADAPTATION ─────────────────────────────
export const culturalAdaptation = {
  analyze: (brand_url: string, target_regions: string[] = []) =>
    api.post<{ data: CulturalAdaptationResult }>('/api/v1/functions/cultural-adaptation', {
      brand_url, target_regions
    }).then(r => r.data.data),

  guidelines: (region?: string) =>
    region
      ? api.get(`/api/v1/functions/cultural-adaptation/guidelines/${region}`).then(r => r.data)
      : api.get('/api/v1/functions/cultural-adaptation/guidelines').then(r => r.data),

  regions: () =>
    api.get('/api/v1/functions/cultural-adaptation/regions').then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/cultural-adaptation/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: CulturalAdaptationResult }>(`/api/v1/functions/cultural-adaptation/${id}`)
      .then(r => r.data.data),
}
```

---

## 5. Security Funksiyalar

```typescript
// services/security.service.ts
import { api } from '@/lib/api'
import {
  Hallucination, BlockedStatement, ForensicResult,
  ZeroBiasResult, LegalGuardResult
} from '@/types'

// ─── HALLUCINATION MONITOR ─────────────────────────────
export const hallucinationMonitor = {
  report: (data: {
    brand_url: string
    source_ai: string
    content: string
    severity: 'low' | 'medium' | 'high' | 'critical'
    context_url?: string
  }) =>
    api.post<{ data: Hallucination }>('/api/v1/hallucinations', data)
      .then(r => r.data.data),

  list: (params?: { status?: string; severity?: string; page?: number; limit?: number }) =>
    api.get('/api/v1/hallucinations', { params }).then(r => r.data),

  stats: () =>
    api.get('/api/v1/hallucinations/stats').then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: Hallucination }>(`/api/v1/hallucinations/${id}`)
      .then(r => r.data.data),

  updateStatus: (id: string, status: Hallucination['status']) =>
    api.put(`/api/v1/hallucinations/${id}/status`, { status }),

  // Function endpoint (alias)
  feed: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/hallucination-monitor/feed', { params: { page, limit } })
      .then(r => r.data),
}

// ─── HALLUCINATION SHIELD ─────────────────────────────
// ⚠️ Majburiy fieldlar: source_ai, false_statement, brand_url, severity
// source_ai: 'chatgpt' | 'gemini' | 'perplexity' | 'claude' | 'bing_ai' | 'other'
// severity: 'low' | 'medium' | 'high' | 'critical'
export const hallucinationShield = {
  block: (data: {
    source_ai: 'chatgpt' | 'gemini' | 'perplexity' | 'claude' | 'bing_ai' | 'other'
    false_statement: string
    brand_url: string
    severity: 'low' | 'medium' | 'high' | 'critical'
    hallucination_id?: string
    evidence?: any
  }) =>
    api.post<{ data: BlockedStatement }>('/api/v1/functions/hallucination-shield/block', data)
      .then(r => r.data.data),

  // id = blocked_statement ID, verified_fact = to'g'ri ma'lumot
  replace: (id: string, verified_fact: string) =>
    api.post('/api/v1/functions/hallucination-shield/replace', { id, verified_fact }),

  list: (params?: { status?: string; page?: number; limit?: number }) =>
    api.get('/api/v1/functions/hallucination-shield/blocked-statements', { params })
      .then(r => r.data),

  stats: () =>
    api.get('/api/v1/functions/hallucination-shield/stats').then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: BlockedStatement }>(`/api/v1/functions/hallucination-shield/${id}`)
      .then(r => r.data.data),
}

// ─── HALLUCINATION FORENSIC ─────────────────────────────
// ⚠️ Majburiy: brand_url, false_statement, source_ai
export const hallucinationForensic = {
  investigate: (data: {
    brand_url: string
    false_statement: string
    source_ai: 'chatgpt' | 'gemini' | 'perplexity' | 'claude' | 'bing_ai' | 'other'
    hallucination_id?: string
  }) =>
    api.post<{ data: ForensicResult }>('/api/v1/functions/hallucination-forensic/investigate', data)
      .then(r => r.data.data),

  getResult: (investigation_id: string) =>
    api.get(`/api/v1/functions/hallucination-forensic/results/${investigation_id}`)
      .then(r => r.data),

  sourceChain: (brand_url: string) =>
    api.get('/api/v1/functions/hallucination-forensic/source-chain', {
      params: { brand_url }
    }).then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/hallucination-forensic/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: ForensicResult }>(`/api/v1/functions/hallucination-forensic/${id}`)
      .then(r => r.data.data),
}

// ─── ZERO-BIAS AUDIT ─────────────────────────────
export const zeroBiasAudit = {
  check: (brand_url: string) =>
    api.post<{ data: ZeroBiasResult }>('/api/v1/functions/zero-bias-audit/check', { brand_url })
      .then(r => r.data.data),

  biasScore: (brand_url: string) =>
    api.get('/api/v1/functions/zero-bias-audit/bias-score', { params: { brand_url } })
      .then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/zero-bias-audit/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: ZeroBiasResult }>(`/api/v1/functions/zero-bias-audit/${id}`)
      .then(r => r.data.data),
}

// ─── LEGAL AI GUARD ─────────────────────────────
export const legalAIGuard = {
  verifyFacts: (brand_url: string, claims: string[]) =>
    api.post<{ data: LegalGuardResult }>('/api/v1/functions/legal-ai-guard/verify-facts', {
      brand_url, claims
    }).then(r => r.data.data),

  addWatermark: (brand_url: string, content: string) =>
    api.post<{ data: { watermark: string; hash: string } }>(
      '/api/v1/functions/legal-ai-guard/add-watermark',
      { brand_url, content }
    ).then(r => r.data.data),

  certificate: (brand_url: string) =>
    api.get('/api/v1/functions/legal-ai-guard/certificate', { params: { brand_url } })
      .then(r => r.data),

  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/legal-ai-guard/history', { params: { page, limit } })
      .then(r => r.data),

  getById: (id: string) =>
    api.get<{ data: LegalGuardResult }>(`/api/v1/functions/legal-ai-guard/${id}`)
      .then(r => r.data.data),
}
```

---

## 6. Strategy Funksiyalar

```typescript
// services/strategy.service.ts
import { api } from '@/lib/api'

export const aiPRRank = {
  analyze: (brand_url: string, keywords: string[] = []) =>
    api.post('/api/v1/functions/ai-pr-rank', { brand_url, keywords }).then(r => r.data.data),
  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/ai-pr-rank/history', { params: { page, limit } }).then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/functions/ai-pr-rank/${id}`).then(r => r.data.data),
}

export const reputationInsurance = {
  assess: (brand_url: string, coverage_amount?: number) =>
    api.post('/api/v1/functions/reputation-insurance', { brand_url, coverage_amount })
      .then(r => r.data.data),
  activate: (brand_url: string, plan: string) =>
    api.post('/api/v1/functions/reputation-insurance/activate', { brand_url, plan }),
  plans: () =>
    api.get('/api/v1/functions/reputation-insurance/plans').then(r => r.data),
  claims: (brand_url: string) =>
    api.get('/api/v1/functions/reputation-insurance/claims', { params: { brand_url } })
      .then(r => r.data),
  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/reputation-insurance/history', { params: { page, limit } })
      .then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/functions/reputation-insurance/${id}`).then(r => r.data.data),
}

export const roiPredictor = {
  predict: (brand_url: string, investment: number) =>
    api.post('/api/v1/functions/roi-predictor', { brand_url, investment }).then(r => r.data.data),
  calculate: (brand_url: string, investment: number) =>
    api.post('/api/v1/functions/roi-predictor/calculate', { brand_url, investment })
      .then(r => r.data.data),
  scenarios: (brand_url: string, scenarios: { investment: number }[]) =>
    api.post('/api/v1/functions/roi-predictor/scenarios', { brand_url, scenarios })
      .then(r => r.data),
  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/roi-predictor/history', { params: { page, limit } }).then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/functions/roi-predictor/${id}`).then(r => r.data.data),
}

export const emotionalScore = {
  analyze: (brand_url: string) =>
    api.post('/api/v1/functions/emotional-score', { brand_url }).then(r => r.data.data),
  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/emotional-score/history', { params: { page, limit } }).then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/functions/emotional-score/${id}`).then(r => r.data.data),
}

export const competitorAnalysis = {
  analyze: (brand_url: string, competitors: string[]) =>
    api.post('/api/v1/functions/competitor-analysis', { brand_url, competitors })
      .then(r => r.data.data),
  comparison: (brand_url: string) =>
    api.get('/api/v1/functions/competitor-analysis/comparison', { params: { brand_url } })
      .then(r => r.data),
  benchmarks: (brand_url: string) =>
    api.get('/api/v1/functions/competitor-analysis/benchmarks', { params: { brand_url } })
      .then(r => r.data),
  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/competitor-analysis/history', { params: { page, limit } }).then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/functions/competitor-analysis/${id}`).then(r => r.data.data),
}

export const dataLicensing = {
  analyze: (brand_url: string) =>
    api.post('/api/v1/functions/data-licensing', { brand_url }).then(r => r.data.data),
  sell: (brand_url: string, package_type: string) =>
    api.post('/api/v1/functions/data-licensing/sell', { brand_url, package: package_type }),
  packages: () =>
    api.get('/api/v1/functions/data-licensing/packages').then(r => r.data),
  revenue: (brand_url: string) =>
    api.get('/api/v1/functions/data-licensing/revenue', { params: { brand_url } }).then(r => r.data),
  history: (page = 1, limit = 20) =>
    api.get('/api/v1/functions/data-licensing/history', { params: { page, limit } }).then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/functions/data-licensing/${id}`).then(r => r.data.data),
}
```

---

## 7. Agentlar

```typescript
// services/agent.service.ts
import { api } from '@/lib/api'
import { Agent, AgentRun, VisionForensicTask } from '@/types'

// ─── UMUMIY AGENT API ─────────────────────────────
export const agentService = {
  list: () =>
    api.get<{ list: Agent[] }>('/api/v1/agents').then(r => r.data.list),

  getBySlug: (slug: string) =>
    api.get<{ data: Agent }>(`/api/v1/agents/${slug}`).then(r => r.data.data),

  // Generic start (har qanday agent uchun)
  start: (agent_slug: string, input_data: any = {}) =>
    api.post<{ data: AgentRun }>('/api/v1/agents/start', {
      agent_slug, input_data
    }).then(r => r.data.data),

  listRuns: (page = 1, limit = 20) =>
    api.get('/api/v1/agents/runs', { params: { page, limit } }).then(r => r.data),

  getRun: (run_id: string) =>
    api.get<{ data: AgentRun }>(`/api/v1/agents/runs/${run_id}`).then(r => r.data.data),

  stopRun: (run_id: string) =>
    api.post(`/api/v1/agents/runs/${run_id}/stop`),
}

// ─── VISION FORENSIC ─────────────────────────────
export const visionForensicAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/vision-forensic/start', { brand_url }).then(r => r.data.data),
  status: (id?: string) =>
    api.get('/api/v1/agents/vision-forensic/status', id ? { params: { id } } : undefined)
      .then(r => r.data),
  results: () =>
    api.get('/api/v1/agents/vision-forensic/results').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/vision-forensic/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/vision-forensic/${id}`).then(r => r.data.data),
}

// ─── SEMANTIC AUDITOR ─────────────────────────────
export const semanticAuditorAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/semantic-auditor/start', { brand_url }).then(r => r.data.data),
  findings: () =>
    api.get('/api/v1/agents/semantic-auditor/findings').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/semantic-auditor/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/semantic-auditor/${id}`).then(r => r.data.data),
}

// ─── OSINT TRACKER ─────────────────────────────
export const osintTrackerAgent = {
  start: (brand_url: string, keywords: string[] = []) =>
    api.post('/api/v1/agents/osint-tracker/start', { brand_url, keywords }).then(r => r.data.data),
  findings: () =>
    api.get('/api/v1/agents/osint-tracker/findings').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/osint-tracker/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/osint-tracker/${id}`).then(r => r.data.data),
}

// ─── GOV LIAISON ─────────────────────────────
export const govLiaisonAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/gov-liaison/start', { brand_url }).then(r => r.data.data),
  registrySync: () =>
    api.get('/api/v1/agents/gov-liaison/registry-sync').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/gov-liaison/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/gov-liaison/${id}`).then(r => r.data.data),
}

// ─── PREDICTIVE COORD ─────────────────────────────
export const predictiveCoordAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/predictive-coord/start', { brand_url }).then(r => r.data.data),
  defensePlan: () =>
    api.get('/api/v1/agents/predictive-coord/defense-plan').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/predictive-coord/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/predictive-coord/${id}`).then(r => r.data.data),
}

// ─── AI AMBASSADORS ─────────────────────────────
export const aiAmbassadorsAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/ai-ambassadors/start', { brand_url }).then(r => r.data.data),
  chat: (brand_url: string, message: string) =>
    api.post('/api/v1/agents/ai-ambassadors/chat', { brand_url, message }).then(r => r.data.data),
  knowledgeBase: () =>
    api.get('/api/v1/agents/ai-ambassadors/knowledge-base').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/ai-ambassadors/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/ai-ambassadors/${id}`).then(r => r.data.data),
}

// ─── MAAP AGENTS ─────────────────────────────
export const maapAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/maap-agents/start', { brand_url }).then(r => r.data.data),
  results: () =>
    api.get('/api/v1/agents/maap-agents/results').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/maap-agents/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/maap-agents/${id}`).then(r => r.data.data),
}

// ─── HALLUCINATION FORENSIC AGENT ─────────────────────────────
export const hallucinationForensicAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/hallucination-forensic/start', { brand_url }).then(r => r.data.data),
  investigate: (brand_url: string) =>
    api.post('/api/v1/agents/hallucination-forensic/investigate', { brand_url }).then(r => r.data.data),
  report: () =>
    api.get('/api/v1/agents/hallucination-forensic/report').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/hallucination-forensic/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/hallucination-forensic/${id}`).then(r => r.data.data),
}

// ─── LEGAL AI GUARD AGENT ─────────────────────────────
export const legalAIGuardAgent = {
  start: (brand_url: string) =>
    api.post('/api/v1/agents/legal-ai-guard/start', { brand_url }).then(r => r.data.data),
  verify: (brand_url: string) =>
    api.post('/api/v1/agents/legal-ai-guard/verify', { brand_url }).then(r => r.data.data),
  certificates: () =>
    api.get('/api/v1/agents/legal-ai-guard/certificates').then(r => r.data),
  history: () =>
    api.get('/api/v1/agents/legal-ai-guard/history').then(r => r.data),
  getById: (id: string) =>
    api.get(`/api/v1/agents/legal-ai-guard/${id}`).then(r => r.data.data),
}
```

---

## 8. WebSocket

```typescript
// lib/websocket.ts

const BASE_WS = process.env.NEXT_PUBLIC_WS_URL || 'ws://localhost:8080'

// WebSocket ulanishda token Header orqali yuboriladi
// Ba'zi browser'lar WebSocket headerini qo'llab-quvvatlamasligi mumkin
// Bunday holda URL'ga token qo'shing: ws://...?token=<jwt>

export function createWebSocket(
  path: string,
  onMessage: (data: any) => void,
  onError?: (e: Event) => void
): WebSocket {
  const token = localStorage.getItem('access_token')
  // Token URL orqali yuboriladi (WebSocket header ishonchsiz)
  const url = `${BASE_WS}${path}?token=${token}`
  const ws = new WebSocket(url)

  ws.onopen = () => console.log(`WS connected: ${path}`)
  ws.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data)
      onMessage(data)
    } catch {
      onMessage(e.data)
    }
  }
  ws.onerror = onError ?? ((e) => console.error('WS error', e))
  ws.onclose = () => console.log(`WS closed: ${path}`)

  return ws
}

// ─── Foydalanish ─────────────────────────────

// 1. Global Metrics (har 5 sekundda keladi)
export function connectGlobalMetrics(onUpdate: (metrics: any) => void) {
  return createWebSocket('/ws/global-metrics', onUpdate)
}

// 2. Hallucination Monitor (yangi hallucination bo'lganda keladi)
export function connectHallucinationMonitor(onAlert: (alert: any) => void) {
  return createWebSocket('/ws/hallucination-monitor', onAlert)
}

// 3. OSINT Tracker (user-specific)
export function connectOSINTTracker(userId: string, onFinding: (finding: any) => void) {
  return createWebSocket(`/ws/osint-tracker/${userId}`, onFinding)
}
```

### React Hook sifatida:

```typescript
// hooks/useWebSocket.ts
import { useEffect, useRef, useCallback } from 'react'

export function useWebSocket(
  path: string | null,
  onMessage: (data: any) => void
) {
  const wsRef = useRef<WebSocket | null>(null)

  const connect = useCallback(() => {
    if (!path) return
    const token = localStorage.getItem('access_token')
    const BASE_WS = process.env.NEXT_PUBLIC_WS_URL || 'ws://localhost:8080'
    const ws = new WebSocket(`${BASE_WS}${path}?token=${token}`)

    ws.onmessage = (e) => {
      try { onMessage(JSON.parse(e.data)) } catch { onMessage(e.data) }
    }
    ws.onclose = () => {
      // 3 sekunddan keyin qayta ulanish
      setTimeout(connect, 3000)
    }
    wsRef.current = ws
  }, [path, onMessage])

  useEffect(() => {
    connect()
    return () => wsRef.current?.close()
  }, [connect])

  return wsRef
}

// Foydalanish:
// const ws = useWebSocket('/ws/global-metrics', (data) => setMetrics(data))
```

---

## 9. Xatolarni Boshqarish

```typescript
// lib/error-handler.ts
import { AxiosError } from 'axios'

export interface ApiError {
  status_code: number
  description: string
}

export function handleApiError(error: unknown): ApiError {
  if (error instanceof AxiosError) {
    const data = error.response?.data as ApiError
    return {
      status_code: data?.status_code ?? error.response?.status ?? 500,
      description: data?.description ?? 'Noma\'lum xato yuz berdi',
    }
  }
  return { status_code: 500, description: 'Tarmoq xatosi' }
}

// React Query / TanStack Query bilan foydalanish:
// const { data, error } = useQuery({
//   queryKey: ['flash-index', brandUrl],
//   queryFn: () => flashIndex.analyze(brandUrl),
//   retry: 1,
// })
// if (error) const err = handleApiError(error)

// ─── HTTP status kodlar va ma'nolari ─────────────────────────────
// 200 - Muvaffaqiyatli
// 201 - Yaratildi (POST response)
// 202 - Qabul qilindi (Agent start)
// 400 - Noto'g'ri so'rov (validatsiya xatosi)
// 401 - Token yo'q yoki muddati o'tgan → qayta login
// 403 - Ruxsat yo'q (role mismatch)
// 404 - Topilmadi
// 429 - Rate limit oshdi (login da 5req/min)
// 500 - Server xatosi
```

---

## 10. Endpoint Referanslar

### Public (Token talab qilinmaydi)
```
GET  /health
GET  /metrics
GET  /api/v1/public/express-audit?url=<brand_url>
POST /api/v1/public/express-audit    body: { brand_url } yoki ?url=
```

### Auth
```
POST /api/v1/auth/register
POST /api/v1/auth/verify-email
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout           🔒
POST /api/v1/auth/resend-verification
POST /api/v1/auth/forgot-password
POST /api/v1/auth/reset-password
POST /api/v1/auth/accept-invite
```

### Users & Company
```
GET    /api/v1/users/me            🔒
PUT    /api/v1/users/me            🔒
PUT    /api/v1/users/me/password   🔒
GET    /api/v1/users/:id           🔒
GET    /api/v1/companies/me        🔒
PUT    /api/v1/companies/me        🔒 (owner only)
GET    /api/v1/users               🔒 (owner only)
POST   /api/v1/users/invite        🔒 (owner only)
PUT    /api/v1/users/:id/role      🔒 (owner only)
DELETE /api/v1/users/:id           🔒 (owner only)
```

### Hallucinations
```
POST /api/v1/hallucinations                    🔒
GET  /api/v1/hallucinations                    🔒 ?status=&severity=&page=&limit=
GET  /api/v1/hallucinations/stats              🔒
GET  /api/v1/hallucinations/:id                🔒
PUT  /api/v1/hallucinations/:id/status         🔒
```

### Visibility Functions
```
POST /api/v1/functions/flash-index             🔒
GET  /api/v1/functions/flash-index/history     🔒
GET  /api/v1/functions/flash-index/metrics     🔒
GET  /api/v1/functions/flash-index/:id         🔒

POST /api/v1/functions/geo-grid-map            🔒
POST /api/v1/functions/geo-grid-map/analyze-region 🔒
GET  /api/v1/functions/geo-grid-map/heatmap    🔒
GET  /api/v1/functions/geo-grid-map/regions    🔒
GET  /api/v1/functions/geo-grid-map/history    🔒
GET  /api/v1/functions/geo-grid-map/:id        🔒

POST /api/v1/functions/ai-profile              🔒
GET  /api/v1/functions/ai-profile/history      🔒
GET  /api/v1/functions/ai-profile/current      🔒 ?brand_url=
GET  /api/v1/functions/ai-profile/:id          🔒

POST /api/v1/functions/semantic-auditor        🔒
GET  /api/v1/functions/semantic-auditor/contradictions 🔒
GET  /api/v1/functions/semantic-auditor/history 🔒
GET  /api/v1/functions/semantic-auditor/:id    🔒

POST /api/v1/functions/visibility-map          🔒
GET  /api/v1/functions/visibility-map/overview 🔒
GET  /api/v1/functions/visibility-map/topics   🔒
GET  /api/v1/functions/visibility-map/blind-zones 🔒
GET  /api/v1/functions/visibility-map/history  🔒
GET  /api/v1/functions/visibility-map/:id      🔒

POST /api/v1/functions/competitor-void         🔒
GET  /api/v1/functions/competitor-void/opportunities 🔒
GET  /api/v1/functions/competitor-void/market-gaps 🔒
GET  /api/v1/functions/competitor-void/history 🔒
GET  /api/v1/functions/competitor-void/:id     🔒

POST /api/v1/functions/cultural-adaptation     🔒
GET  /api/v1/functions/cultural-adaptation/regions 🔒
GET  /api/v1/functions/cultural-adaptation/guidelines 🔒 ?region=
GET  /api/v1/functions/cultural-adaptation/guidelines/:region 🔒
GET  /api/v1/functions/cultural-adaptation/history 🔒
GET  /api/v1/functions/cultural-adaptation/:id 🔒

GET  /api/v1/functions/hallucination-monitor/feed  🔒
GET  /api/v1/functions/hallucination-monitor/stats 🔒
```

### Security Functions
```
POST /api/v1/functions/hallucination-shield/block             🔒
POST /api/v1/functions/hallucination-shield/replace           🔒
GET  /api/v1/functions/hallucination-shield/blocked-statements 🔒
GET  /api/v1/functions/hallucination-shield/stats             🔒
GET  /api/v1/functions/hallucination-shield/:id               🔒

POST /api/v1/functions/hallucination-forensic/investigate     🔒
GET  /api/v1/functions/hallucination-forensic/results/:inv_id 🔒
GET  /api/v1/functions/hallucination-forensic/source-chain    🔒
GET  /api/v1/functions/hallucination-forensic/history         🔒
GET  /api/v1/functions/hallucination-forensic/:id             🔒

POST /api/v1/functions/zero-bias-audit/check                  🔒
GET  /api/v1/functions/zero-bias-audit/bias-score             🔒
GET  /api/v1/functions/zero-bias-audit/history                🔒
GET  /api/v1/functions/zero-bias-audit/:id                    🔒

POST /api/v1/functions/legal-ai-guard/verify-facts            🔒
POST /api/v1/functions/legal-ai-guard/add-watermark           🔒
GET  /api/v1/functions/legal-ai-guard/certificate             🔒 ?brand_url=
GET  /api/v1/functions/legal-ai-guard/history                 🔒
GET  /api/v1/functions/legal-ai-guard/:id                     🔒
```

### Strategy Functions
```
POST /api/v1/functions/ai-pr-rank                     🔒
GET  /api/v1/functions/ai-pr-rank/history             🔒
GET  /api/v1/functions/ai-pr-rank/:id                 🔒

POST /api/v1/functions/reputation-insurance           🔒
POST /api/v1/functions/reputation-insurance/activate  🔒
GET  /api/v1/functions/reputation-insurance/plans     🔒
GET  /api/v1/functions/reputation-insurance/claims    🔒
GET  /api/v1/functions/reputation-insurance/history   🔒
GET  /api/v1/functions/reputation-insurance/:id       🔒

POST /api/v1/functions/roi-predictor                  🔒
POST /api/v1/functions/roi-predictor/calculate        🔒
POST /api/v1/functions/roi-predictor/scenarios        🔒
GET  /api/v1/functions/roi-predictor/history          🔒
GET  /api/v1/functions/roi-predictor/:id              🔒

POST /api/v1/functions/emotional-score                🔒
GET  /api/v1/functions/emotional-score/history        🔒
GET  /api/v1/functions/emotional-score/:id            🔒

POST /api/v1/functions/competitor-analysis            🔒
POST /api/v1/functions/competitor-analysis/analyze    🔒
GET  /api/v1/functions/competitor-analysis/comparison 🔒
GET  /api/v1/functions/competitor-analysis/benchmarks 🔒
GET  /api/v1/functions/competitor-analysis/history    🔒
GET  /api/v1/functions/competitor-analysis/:id        🔒

POST /api/v1/functions/data-licensing                 🔒
POST /api/v1/functions/data-licensing/sell            🔒
GET  /api/v1/functions/data-licensing/packages        🔒
GET  /api/v1/functions/data-licensing/revenue         🔒
GET  /api/v1/functions/data-licensing/history         🔒
GET  /api/v1/functions/data-licensing/:id             🔒
```

### Agents
```
GET  /api/v1/agents                              🔒
GET  /api/v1/agents/:slug                        🔒
POST /api/v1/agents/start                        🔒
GET  /api/v1/agents/runs                         🔒
GET  /api/v1/agents/runs/:run_id                 🔒
POST /api/v1/agents/runs/:run_id/stop            🔒

POST /api/v1/agents/vision-forensic/start        🔒
GET  /api/v1/agents/vision-forensic/history      🔒
GET  /api/v1/agents/vision-forensic/:id          🔒

POST /api/v1/agents/semantic-auditor/start       🔒
GET  /api/v1/agents/semantic-auditor/findings    🔒
GET  /api/v1/agents/semantic-auditor/history     🔒
GET  /api/v1/agents/semantic-auditor/:id         🔒

POST /api/v1/agents/osint-tracker/start          🔒
GET  /api/v1/agents/osint-tracker/findings       🔒
GET  /api/v1/agents/osint-tracker/history        🔒
GET  /api/v1/agents/osint-tracker/:id            🔒

POST /api/v1/agents/gov-liaison/start            🔒
GET  /api/v1/agents/gov-liaison/registry-sync    🔒
GET  /api/v1/agents/gov-liaison/history          🔒
GET  /api/v1/agents/gov-liaison/:id              🔒

POST /api/v1/agents/predictive-coord/start       🔒
GET  /api/v1/agents/predictive-coord/defense-plan 🔒
GET  /api/v1/agents/predictive-coord/history     🔒
GET  /api/v1/agents/predictive-coord/:id         🔒

POST /api/v1/agents/ai-ambassadors/start         🔒
POST /api/v1/agents/ai-ambassadors/chat          🔒
GET  /api/v1/agents/ai-ambassadors/knowledge-base 🔒
GET  /api/v1/agents/ai-ambassadors/history       🔒
GET  /api/v1/agents/ai-ambassadors/:id           🔒

POST /api/v1/agents/maap-agents/start            🔒
GET  /api/v1/agents/maap-agents/results          🔒
GET  /api/v1/agents/maap-agents/history          🔒
GET  /api/v1/agents/maap-agents/:id              🔒

POST /api/v1/agents/hallucination-forensic/start      🔒
POST /api/v1/agents/hallucination-forensic/investigate 🔒
GET  /api/v1/agents/hallucination-forensic/report     🔒
GET  /api/v1/agents/hallucination-forensic/history    🔒
GET  /api/v1/agents/hallucination-forensic/:id        🔒

POST /api/v1/agents/legal-ai-guard/start         🔒
POST /api/v1/agents/legal-ai-guard/verify        🔒
GET  /api/v1/agents/legal-ai-guard/certificates  🔒
GET  /api/v1/agents/legal-ai-guard/history       🔒
GET  /api/v1/agents/legal-ai-guard/:id           🔒
```

### WebSocket
```
WS /ws/global-metrics              🔒 (JWT required)
WS /ws/hallucination-monitor       🔒
WS /ws/osint-tracker/:user_id      🔒
```

---

## Muhim Eslatmalar

### 1. Mock ML Engine
Hozirgi versiyada barcha AI analiz **mock** — haqiqiy ChatGPT/Gemini chaqirilmaydi.
Response `score` qiymatlari haqiqiy emas (random mock ma'lumot).
Bu production'da real ML engine bilan almashtiriladi.

### 2. Agent Status
Agent `start` bo'lganda `status: "pending"` qaytadi.
Haqiqiy tizimda: `pending → running → completed`.
Frontend polling yoki WebSocket orqali statusni kuzatishi kerak.

### 3. Pagination
Barcha `history` endpointlar:
```
?page=1&limit=20
```
Response:
```json
{
  "list": [...],
  "meta": { "total": 100, "page": 1, "page_size": 20, "page_count": 5 }
}
```

### 4. JWT Token muddati
- `access_token`: **15 daqiqa**
- `refresh_token`: **7 kun**
- Axios interceptor avtomatik yangilaydi (§1.1 ga qarang)

### 5. Company Isolation
Har bir foydalanuvchi faqat o'z kompaniyasining ma'lumotlarini ko'radi.
Backend JWT'dan `company_id` oladi va filtrni o'zi qo'llaydi.
Frontend tomondan qo'shimcha filtr kerak emas.

### 6. Roles
```
company_owner    → hammasi
company_manager  → o'qish + ba'zi write
analyst          → faqat o'qish
```

---

*Tedoo.ai Frontend Integration Guide v1.0*
