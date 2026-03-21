# ATHLON

**Para-Sports Institute**

---

**Architecture & Design Document**

Media Management for Project Reports | POC v1.0

Version 1.0 • March 2026

Classification: Internal Use

---

## Table of Contents

1. [Overview & Objectives](#1-overview--objectives)
2. [Constraints & Assumptions](#2-constraints--assumptions)
3. [General Architecture (MVC)](#3-general-architecture-mvc)
4. [Technology Stack & Free Infrastructure](#4-technology-stack--free-infrastructure)
5. [Data Model](#5-data-model)
6. [API — Service Contracts](#6-api--service-contracts)
7. [Frontend — Pages & Components](#7-frontend--pages--components)
8. [Authentication & Authorization](#8-authentication--authorization)
9. [Business Rules](#9-business-rules)
10. [Main Flows](#10-main-flows)
11. [Deploy & DevOps](#11-deploy--devops)
12. [Free Tier Limits & Risks](#12-free-tier-limits--risks)
13. [Post-POC Roadmap](#13-post-poc-roadmap)

---

## 1. Overview & Objectives

Athlon is a photographic media reference management system for a para-sports institute. The POC's goal is to validate the complete flow of registering, classifying, filtering, and viewing photo links hosted on Google Drive, without storing binary files in the application.

### 1.1 Problem

The institute produces reports for public funders (municipal, state, federal) and private sponsors. Photos are spread across different Drive folders with no systematic organization by project, sport, or athlete, making it difficult to compile reports.

### 1.2 Solution

A centralized web application that:

- Stores metadata (title, caption, date, author, tags) and the Drive link as a reference;
- Allows classifying media by associating them with funding sources, projects, sports, athletes, and events;
- Provides fast filtering and link export to facilitate report compilation;
- Manages controlled vocabularies (projects, sports, athletes, events, funding sources).

### 1.3 POC Scope

| **Item** | **Included in this POC** |
|---|---|
| Media registration (link + metadata) | Yes |
| Media classification (tagger flow) | Yes |
| Media library with multi-dimension filters | Yes |
| Vocabulary management (CRUD) | Yes (basic screens) |
| Real Drive image preview | No — placeholder |
| Direct download via Drive API | No |
| Role-based access control (multi-tenant) | No — single user per instance |
| Notifications / automated reports | No |
| Offline mode / PWA | No |

---

## 2. Constraints & Assumptions

> **Core Assumptions**
>
> - Zero cost: all infrastructure runs within providers' free tiers.
> - Simple MVC: clear separation between Model (DB), View (React) and Controller (REST API).
> - No binary storage: only Google Drive URLs are persisted.
> - Independent deploy per layer: frontend, backend and database decoupled.
> - Time box: POC deliverable in 2–4 weeks by 1–2 developers.
> - Single user per instance (no multi-tenant in this phase).

- **UI Language:** Brazilian Portuguese (PT-BR) throughout the UI.
- **Target browsers:** Chrome, Firefox, Edge — recent stable versions.
- **Minimum resolution:** 1280px desktop; responsive down to 768px (tablet).
- **Authentication:** Firebase Authentication (Google OAuth + email/password).

---

## 3. General Architecture (MVC)

### 3.1 Layer Diagram

```
┌─────────────────────────────────────────────────────────────┐
│ VIEW — React (Next.js)                                       │
│ Login │ Home │ Media Library │ Classification │ Vocabularies │
│ Deploy: Vercel (CDN global)                                  │
├─────────────────────────────────────────────────────────────┤
│ CONTROLLER — Go 1.22 + Chi Router                            │
│ REST API │ JWT Authentication │ Business Rules               │
│ Deploy: Google Cloud Run (static binary ~10 MB)              │
├─────────────────────────────────────────────────────────────┤
│ MODEL — PostgreSQL (Neon.tech)                               │
│ Tables: media, projects, sports, athletes, etc.              │
│ Managed free DB — 0.5 GB storage, 1 branch                  │
├─────────────────────────────────────────────────────────────┤
│ AUTH — Firebase Authentication                               │
│ Google OAuth / Email+Password │ ID Token → API verifies      │
└─────────────────────────────────────────────────────────────┘
```

### 3.2 Request Flow

1. User accesses the frontend (Vercel);
2. Firebase returns an ID Token after login;
3. Frontend sends ID Token in `Authorization: Bearer <token>` header;
4. API (Cloud Run) verifies the token via Firebase Admin SDK;
5. API queries/persists in PostgreSQL (Neon) and returns JSON;
6. Frontend renders the data.

---

## 4. Technology Stack & Free Infrastructure

### 4.1 Frontend

| **Technology** | **Version / Tier** | **Rationale** |
|---|---|---|
| Next.js 14 (App Router) | MIT — open source | SSR/SSG + native routing; trivial deploy on Vercel |
| React 18 | MIT | Mature ecosystem; state management with Zustand |
| TypeScript | Apache 2.0 | Type safety; improves DX and reduces bugs |
| Tailwind CSS 3 | MIT | Utilities; lightweight design system without CSS-in-JS runtime |
| shadcn/ui + Radix UI | MIT | Accessible (WCAG AA) components out of the box |
| React Hook Form + Zod | MIT | Client-side form validation |
| TanStack Query v5 | MIT | Server-state cache and synchronization |
| Vercel (hosting) | Free tier | 100 GB bandwidth/month; unlimited builds; global CDN |

### 4.2 Backend

| **Technology** | **Version / Tier** | **Rationale** |
|---|---|---|
| Go 1.22 | BSD 3-Clause | Static binary; startup <50ms; ideal for Cloud Run with scaling to zero |
| Chi v5 (router) | MIT | Lightweight idiomatic router; composable middleware; zero external dependencies |
| pgx v5 (driver PostgreSQL) | MIT | Native Go driver for Postgres; high performance; pgxpool support |
| golang-migrate | MIT | Versioned SQL migrations; runs as initialization step in the container |
| firebase-admin-go | Apache 2.0 | Server-side ID Token verification via Firebase Admin SDK |
| go-playground/validator | MIT | Declarative struct validation via struct tags |
| Docker (multi-stage build) | Apache 2.0 | Final image ~15 MB (scratch + binary); ultra-fast cold start |
| Google Cloud Run | Free tier | 2M requests/month; 360K CPU-sec; cold start <200ms with Go |
| Google Artifact Registry | Free tier | 0.5 GB Docker image storage |

### 4.3 Database

| **Technology** | **Version / Tier** | **Rationale** |
|---|---|---|
| PostgreSQL 15 via Neon.tech | Free tier | 0.5 GB storage; serverless; connection pooling via PgBouncer |
| Alternative: Supabase | Free tier | 500 MB; pauses after 1 week inactive — less ideal for POC |
| Alternative: Railway | Trial $5 | Simpler, but has cost after trial |

### 4.4 Authentication

| **Technology** | **Version / Tier** | **Rationale** |
|---|---|---|
| Firebase Authentication | Free tier | 10K MAUs/month; Google OAuth + email/password |
| Discarded alternative: Keycloak | Open source | Requires dedicated server — extra cost in POC |
| Discarded alternative: Auth0 | Limited free tier | 7K free MAUs; simpler than Keycloak |

> **Why Firebase Auth and not Keycloak?**
>
> Keycloak requires JVM + dedicated instance (min. ~512 MB RAM), which consumes the Cloud Run free credit quickly. Firebase Authentication is serverless, zero-config and operates entirely within Google's free tier, keeping the POC cost at zero. For production with enterprise SSO requirements, Keycloak or Auth0 would be reconsidered.

---

## 5. Data Model

### 5.1 Entity-Relationship Diagram (simplified)

```
funding_sources (1) ──< projects (N) >──── sports
                                │
                          project_sports
                                │
media (N) >──────────────── media_projects    athletes
      │                     media_sports       events
      ├── media_athletes
      └── media_events
```

### 5.2 Tables — DDL Summary

#### funding_sources

| **Column** | **Type / Constraint** |
|---|---|
| id | UUID PRIMARY KEY DEFAULT gen_random_uuid() |
| nome | VARCHAR(100) NOT NULL UNIQUE |
| type | ENUM('municipal','state','federal','sponsorship') NOT NULL |
| created_at | TIMESTAMPTZ DEFAULT NOW() |
| updated_at | TIMESTAMPTZ DEFAULT NOW() |

#### projects

| **Column** | **Type / Constraint** |
|---|---|
| id | UUID PRIMARY KEY DEFAULT gen_random_uuid() |
| nome | VARCHAR(200) NOT NULL |
| description | TEXT |
| funding_source_id | UUID REFERENCES funding_sources(id) NOT NULL |
| active | BOOLEAN DEFAULT TRUE |
| created_at | TIMESTAMPTZ DEFAULT NOW() |
| updated_at | TIMESTAMPTZ DEFAULT NOW() |

#### sports

| **Column** | **Type / Constraint** |
|---|---|
| id | UUID PRIMARY KEY DEFAULT gen_random_uuid() |
| nome | VARCHAR(100) NOT NULL UNIQUE |
| created_at | TIMESTAMPTZ DEFAULT NOW() |

#### project_sports (associative table)

| **Column** | **Type / Constraint** |
|---|---|
| project_id | UUID REFERENCES projects(id) ON DELETE CASCADE |
| sport_id | UUID REFERENCES sports(id) ON DELETE CASCADE |
| PRIMARY KEY | (project_id, sport_id) |

#### athletes

| **Column** | **Type / Constraint** |
|---|---|
| id | UUID PRIMARY KEY DEFAULT gen_random_uuid() |
| nome | VARCHAR(200) NOT NULL |
| primary_sport_id | UUID REFERENCES sports(id) |
| active | BOOLEAN DEFAULT TRUE |
| created_at | TIMESTAMPTZ DEFAULT NOW() |
| updated_at | TIMESTAMPTZ DEFAULT NOW() |

#### events

| **Column** | **Type / Constraint** |
|---|---|
| id | UUID PRIMARY KEY DEFAULT gen_random_uuid() |
| nome | VARCHAR(200) NOT NULL |
| description | TEXT |
| start_date | DATE |
| end_date | DATE |
| created_at | TIMESTAMPTZ DEFAULT NOW() |
| updated_at | TIMESTAMPTZ DEFAULT NOW() |

#### media

| **Column** | **Type / Constraint** |
|---|---|
| id | UUID PRIMARY KEY DEFAULT gen_random_uuid() |
| drive_url | TEXT NOT NULL |
| drive_url_hash | CHAR(64) NOT NULL UNIQUE — SHA-256 for deduplication |
| title | VARCHAR(300) |
| caption | TEXT |
| media_date | DATE |
| author | VARCHAR(200) |
| classified | BOOLEAN DEFAULT FALSE |
| created_by | VARCHAR(200) — Firebase UID |
| created_at | TIMESTAMPTZ DEFAULT NOW() |
| updated_at | TIMESTAMPTZ DEFAULT NOW() |

#### media_projects / media_sports / media_athletes / media_events

All follow the same N:N associative table pattern with FK to `media(id)` and the corresponding entity. `ON DELETE CASCADE` on both FKs.

### 5.3 Recommended Indexes

```sql
CREATE INDEX ON media(media_date DESC);
CREATE INDEX ON media(classified);
CREATE INDEX ON media(drive_url_hash); -- fast deduplication
CREATE INDEX ON media_projects(project_id);
CREATE INDEX ON media_projects(media_id);
-- GIN index on title + caption for full-text search (pg_trgm)
```

---

## 6. API — Service Contracts

The API follows REST with JSON. All endpoints (except health check) require the header:

```
Authorization: Bearer <Firebase ID Token>
```

### 6.1 Endpoint Groups

#### Media — /api/v1/media

| **Method** | **Path** | **Description** |
|---|---|---|
| GET | /api/v1/media | List with filters, pagination and sorting |
| POST | /api/v1/media | Register new media (duplicate check) |
| GET | /api/v1/media/{id} | Full detail of a media item |
| PATCH | /api/v1/media/{id} | Update metadata and/or classification |
| DELETE | /api/v1/media/{id} | Remove media and its associations |
| POST | /api/v1/media/batch | Batch import of multiple links |

#### List Parameters (GET /api/v1/media)

| **Query Param** | **Type / Description** |
|---|---|
| q | string — full-text search on title and caption |
| fonte_ids | array[uuid] — OR filter on funding sources |
| projeto_ids | array[uuid] — OR filter on projects |
| modalidade_ids | array[uuid] — OR filter on sports |
| atleta_ids | array[uuid] — OR filter on athletes |
| evento_ids | array[uuid] — OR filter on events |
| data_inicio / data_fim | date (YYYY-MM-DD) — media date range |
| classified | boolean — optional |
| page | int, default 1 |
| page_size | int, default 20, max 100 |
| order_by | string: `media_date_desc` (default) \| `media_date_asc` \| `created_at_desc` |

#### Standard paginated response

```json
{ "items": [...], "total": 1247, "page": 1, "page_size": 20, "pages": 63 }
```

#### Vocabularies — Common Pattern

| **Resource** | **Base Path** | **Available Endpoints** |
|---|---|---|
| Funding Sources | /api/v1/funding-sources | GET (list), POST, GET /{id}, PATCH /{id}, DELETE /{id} |
| Projects | /api/v1/projects | GET, POST, GET /{id}, PATCH /{id}, DELETE /{id} |
| Sports | /api/v1/sports | GET, POST, GET /{id}, PATCH /{id}, DELETE /{id} |
| Athletes | /api/v1/athletes | GET, POST, GET /{id}, PATCH /{id}, DELETE /{id} |
| Events | /api/v1/events | GET, POST, GET /{id}, PATCH /{id}, DELETE /{id} |

#### Auxiliary Endpoints — Dependencies

| **Endpoint** | **Description** |
|---|---|
| GET /api/v1/projects/{id}/sports | Returns sports linked to a project |
| GET /api/v1/funding-sources/{id}/projects | Returns projects of a funding source |
| GET /api/v1/media/classification/next | Returns the next unclassified media item (for the classification flow) |
| GET /health | Public health check (Cloud Run liveness probe) |

### 6.2 Media Schema (Go struct)

```go
type MediaCreateRequest struct {
    DriveURL   string    // json: "drive_url"  | validate: "required,url"
    Title      *string   // json: "title"      | validate: "omitempty,max=300"
    Caption    *string   // json: "caption"
    MediaDate  *string   // json: "media_date" | validate: "omitempty"
    Author     *string   // json: "author"     | validate: "omitempty,max=200"
    ProjectIDs []string  // json: "project_ids"  | validate: "dive,uuid4"
    SportIDs   []string  // json: "sport_ids"    | validate: "dive,uuid4"
    AthleteIDs []string  // json: "athlete_ids"  | validate: "dive,uuid4"
    EventIDs   []string  // json: "event_ids"    | validate: "dive,uuid4"
}
```

### 6.3 HTTP Response Codes

| **HTTP Status** | **Usage** |
|---|---|
| 200 OK | GET with result, PATCH successful |
| 201 Created | POST with successful creation |
| 204 No Content | DELETE successful |
| 400 Bad Request | Invalid data (Go struct validation via go-playground/validator) |
| 401 Unauthorized | Token missing or expired |
| 403 Forbidden | Operation not permitted |
| 409 Conflict | Duplicate link (drive_url_hash already exists) |
| 422 Unprocessable Entity | Business rule violation (e.g.: sport without project) |
| 500 Internal Server Error | Unexpected errors |

---

## 7. Frontend — Pages & Components

### 7.1 Route Structure (Next.js App Router)

| **Route** | **Page / Component** |
|---|---|
| /login | Login — centered card, Firebase Auth |
| / | Home — greeting, shortcuts, app shell |
| /library | Media Library — filters + results grid |
| /classification | Media Classification — stage + tag dock |
| /vocabularies/projects | Projects CRUD |
| /vocabularies/sports | Sports CRUD |
| /vocabularies/athletes | Athletes CRUD |
| /vocabularies/events | Events/Competitions CRUD |
| /vocabularies/funding-sources | Funding Sources CRUD |

### 7.2 App Shell

- **AppBar (top):** Logo + 'Athlon' name, user avatar with dropdown (My profile, Sign out).
- **Fixed sidebar (left):** 240px width; icon + label; items: Library, Classification, Vocabularies (accordion), Sign out.
- **Main content:** Flex-grow; padding 24px; max-width 1280px centered.

### 7.3 Page: Login

- 480px card centered in viewport with logo, title 'Sign In' and subtitle.
- Fields: Email (type=email), Password (type=password, visibility toggle).
- Checkbox 'Remember me' and link 'Forgot password' (no flow in POC).
- Primary button 'Sign In' — loading spinner during authentication.
- Secondary button 'Sign in with Google' via Firebase Google OAuth.
- Error message in AlertBanner when credentials are invalid.

### 7.4 Page: Media Library

- Sticky filter bar at top (elevated z-index); active filter chips below the bar.
- Responsive grid: 4 columns at 1440px, 3 at 1280px, 2 at 768px.
- Media card: 1:1 placeholder thumbnail, Action Rail always visible (Open, Copy link, Download).
- Pagination in footer: 20 items/page, page selector.
- Details modal: full metadata, clickable link, 'Copy link' action.
- States: skeleton loading, empty state (illustration), error with 'Try again' button.
- Tooltip explaining AND semantics between dimensions / OR within the same dimension.

### 7.5 Page: Media Classification

- Central stage: placeholder image, editable title/caption, progress indicator.
- Side thumbnails: previous (left) and next (right), hover overlay on the right.
- Fixed bottom dock: classification fields organized horizontally.
  - **Funding Sources:** read-only chips, derived from selected Projects.
  - **Project(s):** multi-select with search.
  - **Sport(s):** multi-select restricted by Project selection.
  - **Event/Competition:** multi-select with search.
  - **Athlete(s):** multi-select with search.
  - **Media date:** compact date picker.
  - **Author:** optional text input.
- Dock actions: 'Save & next' (primary), 'Save', 'Skip', overflow with 'Discard'.
- Keyboard shortcuts: ←/→ navigate, S saves and advances, P skips, O opens in Drive.
- Confirmation when navigating with unsaved changes.

### 7.6 Component Library

| **Component** | **Variants / States** | **Base Lib** |
|---|---|---|
| Button | primary / secondary / tertiary / danger; default/hover/loading/disabled | shadcn/ui |
| TextField | default / focus / error / disabled; with prefix/suffix icon | shadcn/ui |
| MultiSelect | with internal chips, search, deduplication, disabled options | Radix Combobox |
| DatePicker | compact, range picker | react-day-picker |
| Chip | active filter (with x), read-only tag, disabled | custom + Tailwind |
| MediaCard | default, skeleton, hover | custom |
| Modal | media details; 12px radius; subtle blur overlay | shadcn/ui Dialog |
| Toast | success / error / info; auto-dismiss 3s | shadcn/ui Sonner |
| Skeleton | card, form field, full page | shadcn/ui |
| EmptyState | no results, no media; with SVG illustration | custom |
| Pagination | page selector, previous/next buttons, total info | custom |
| ThumbnailNav | previous/next thumbnail, hover overlay | custom |

---

## 8. Authentication & Authorization

### 8.1 Authentication Flow

1. User fills in email/password (or clicks 'Sign in with Google') on the frontend.
2. Firebase Authentication validates credentials and returns an ID Token (JWT, 1h validity).
3. Frontend stores the token in memory (React context) and the Refresh Token in localStorage.
4. Each API request includes the ID Token in the `Authorization: Bearer <token>` header.
5. Go API verifies the token via firebase-admin-go: `client.Auth(ctx).VerifyIDToken(ctx, token)`; extracts uid and email.
6. Chi middleware injects the authenticated user into `context.Context` via `context.WithValue`; handlers retrieve it without re-verifying.
7. Frontend uses `onIdTokenChanged` from the Firebase SDK to automatically renew the expired token.

### 8.2 Authorization in the POC

> **Simplified model for the POC**
>
> In this POC all authenticated users have the same permissions (full CRUD).
>
> The `created_by` column in the `media` table records the Firebase UID for traceability.
>
> For production, it is recommended to add a `users` table with roles (admin/editor/viewer) and per-endpoint permission checking.

---

## 9. Business Rules

### 9.1 Funding Source Derivation

The Funding Source of a media item is **NOT** selected directly by the user. It is automatically derived from the selected Projects:

- Each Project has exactly one Funding Source (N:1 relationship).
- When selecting one or more Projects in the classification view, the system displays Funding Source chips as read-only, computed from the union of those projects' sources.
- In the Library filter, when selecting Funding Sources, the available Projects list is restricted to projects from those sources.

### 9.2 Project ↔ Sport Dependency

- A Project can have zero or more Sports associated (`project_sports` table).
- When classifying a media item, the available Sports list is the union of the sports from the selected Projects.
- If no Project is selected, no Sport can be selected.
- In the Library, when selecting Projects in the filter, the Sports list is restricted to the union of those projects' sports.
- Sports outside the allowed set are disabled with an explanatory tooltip in the UI.

### 9.3 Media Deduplication

- The `drive_url_hash` field stores the normalized SHA-256 of the Drive URL.
- Normalization: trim, lowercase scheme/host, removal of tracking parameters.
- On registration, the API checks if the hash already exists and returns HTTP 409 with a clear message.
- The frontend displays an AlertBanner with a link to the existing media item.

### 9.4 Filter Semantics

> **AND between dimensions / OR within the same dimension**
>
> Example: Projects = [Project A, Project B] AND Sport = [Athletics]
>
> Returns media items in (Project A OR Project B) AND having (Athletics).
>
> This is shown to the user via tooltip with a help icon in the filter bar.
>
> Generated SQL: `WHERE (project_id IN (...)) AND (sport_id IN (...))`

### 9.5 Tag Deduplication

- When adding repeated tags in a multi-select field, the system silently removes the duplicate.
- Deduplication occurs both on the frontend (before sending) and on the backend (before persisting).

---

## 10. Main Flows

### 10.1 Media Registration

1. User accesses Library → 'Add media' button.
2. Registration modal: pastes the Drive link into the 'Drive URL' field.
3. API checks for duplicate by hash; if found, returns 409 + link to existing media.
4. User fills in title, caption, date, author optionally.
5. Saved as 'unclassified'; added to the classification queue.

### 10.2 Media Classification

1. User accesses Classification; system loads the first unclassified media item.
2. Selects Projects → derived Funding Sources displayed as read-only chips.
3. Selects Sports (only those allowed by the selected projects).
4. Fills in remaining fields and clicks 'Save & next' (or presses S).
5. API persists, marks `classified=true`, advances to next unclassified media item.
6. Last item: button changes to 'Save & finish'; after saving, returns to Home.

### 10.3 Library Filtering

1. User selects Funding Sources → Projects list is filtered.
2. User selects Projects → Sports list is filtered.
3. Each selection generates an active chip with 'x' for individual removal.
4. Grid re-renders with skeletons while waiting for the API response.
5. Clicking a card opens the details modal with all metadata.

---

## 11. Deploy & DevOps

### 11.1 Repository Structure

```
athlon/
├── frontend/                   # Next.js app
│   ├── src/
│   │   ├── app/                # App Router pages
│   │   ├── components/
│   │   ├── hooks/
│   │   └── lib/                # API client, utils
│   └── vercel.json
├── backend/                    # Go app
│   ├── cmd/server/             # main.go — entrypoint
│   ├── internal/
│   │   ├── handler/            # HTTP handlers (Chi routes)
│   │   ├── service/            # Business logic
│   │   ├── repository/         # SQL queries (pgx)
│   │   ├── model/              # Domain structs
│   │   ├── middleware/         # Auth JWT, CORS, logging
│   │   └── config/             # Env vars, Firebase init
│   ├── migrations/             # SQL files (golang-migrate)
│   ├── Dockerfile              # Multi-stage; final image ~15 MB
│   └── go.mod
└── README.md
```

### 11.2 Backend Deploy (Cloud Run)

- Build Docker image and push to Google Artifact Registry;
- Deploy with `gcloud run deploy --min-instances=0 --max-instances=3`;
- Environment variables via Secret Manager (`DATABASE_URL`, `FIREBASE_PROJECT_ID`);
- Health check at `/health` for liveness probe;
- Scaling to zero when idle (no cost during inactive periods).

### 11.3 Frontend Deploy (Vercel)

- Connect GitHub repository → Vercel auto-detects Next.js;
- Environment variables: `NEXT_PUBLIC_API_URL`, Firebase config vars;
- Preview deployments for automatic PRs;
- Free custom domain via `vercel.app`.

### 11.4 Database Migrations

- golang-migrate applied automatically on container startup (`migrate -path ./migrations up`);
- Versioned SQL files in `migrations/`: `000001_init.up.sql` / `000001_init.down.sql`;
- Each new feature adds a sequential up/down pair; never edit an existing migration.

### 11.5 Suggested CI/CD (GitHub Actions — free)

- Push to `main` → tests (`go test ./...`) → multi-stage Docker build → push Artifact Registry → deploy Cloud Run;
- Push to `feature/*` → `go vet`, staticcheck + `go test` only;
- Sensitive variables in GitHub Secrets.

---

## 12. Free Tier Limits & Risks

| **Service** | **Free Tier Limit** | **Risk / Mitigation** |
|---|---|---|
| Cloud Run | 2M req/month, 360K CPU-sec, 180K GB-sec RAM | POC rarely hits this; Go cold start <200ms (vs ~2s Python) — imperceptible to user |
| Neon PostgreSQL | 0.5 GB storage, 1 branch, 191h compute/month | Test dataset stays well below; monitor size |
| Firebase Auth | 10K MAUs/month, unlimited operations | POC has few users; no practical risk |
| Vercel | 100 GB bandwidth/month, unlimited builds | POC won't hit this; small static assets |
| Artifact Registry | 0.5 GB image storage | Image ~300 MB; periodic cleanup of old tags |
| GitHub Actions | 2,000 min/month (public) / 500 min (private) | Simple pipelines (~2 min each); ~250 deploys/month |

> **Main Technical Risks**
>
> 1. **Cloud Run Cold Start:** with Go, cold start is typically <200ms (static binary). Mitigation: generally unnecessary; if critical, `--min-instances=1` (partially leaves free tier).
>
> 2. **Neon Autosuspend:** connection may be slow after inactivity. Mitigation: use connection pooling via PgBouncer (already included in Neon serverless driver).
>
> 3. **No real Drive preview:** placeholder reduces perceived value in validation. Mitigation: document as POC limitation and plan Drive API integration in v2.
>
> 4. **Drive link security:** shareable links are public by nature. Mitigation: instruct the institute to use 'restricted' links (domain-only access).

---

## 13. Post-POC Roadmap

| **Phase** | **Feature** | **Complexity** |
|---|---|---|
| v1.1 | Real preview via Google Drive API (thumbnail endpoint) | Medium |
| v1.1 | File download via Drive API with OAuth2 authentication | High |
| v1.2 | Multi-tenant: multiple institutes isolated by tenant_id | High |
| v1.2 | Roles: admin / editor / viewer with granular permissions | Medium |
| v1.3 | Report export (link list + metadata) in CSV/PDF | Low |
| v1.3 | Batch import via Google Sheets spreadsheet | Medium |
| v2.0 | Drive integration for direct upload (without leaving Athlon) | High |
| v2.0 | Analytics dashboard: media by project, athlete coverage | Medium |
| v2.0 | Public API for integration with institute reporting systems | High |
| v2.1 | Mobile app (React Native) for field classification | High |

---

*Architecture & Design Document — Athlon POC v1.0*

*Prepared for development handoff • March 2026*
