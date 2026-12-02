# LaunchGo Pages
 
> A Cloudflare Pages–style platform written in Go: GitHub login, push-to-deploy via webhooks, content-addressed storage, and host-based serving with instant rollbacks.
 
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
![Status](https://img.shields.io/badge/status-in%20development-orange)
 
**Status:** early development. This README describes the target design; the [roadmap](#roadmap) shows what is already built.
 
---
 
## What it does
 
1. Sign in with your GitHub account.
2. Install the LaunchGo GitHub App on the repositories you want to deploy.
3. Create a project: pick a repository, a production branch, and an output directory (`dist/`, `public/`, or the root).
4. Push. Every push becomes an immutable deployment:
   - the production branch goes live at `https://<project>.launchgo.ai`
   - any other branch gets a preview at `https://<commit>.<project>.launchgo.ai`
5. Watch deploy logs live, and roll back to any previous deployment instantly.
## Why this project exists
 
LaunchGo Pages is a portfolio project built to be small enough to understand line by line, while still exercising the problems real cloud platforms deal with:
 
- **Concurrency:** bounded worker pools uploading files in parallel
- **Queues:** a Postgres-backed job queue with leases and retries
- **Webhooks:** HMAC signature verification and idempotent delivery handling
- **Storage:** content-addressed blobs, so a new deploy only uploads what changed
- **Resilience:** timeouts with `context`, exponential backoff with jitter, permanent vs. transient errors
- **Serving:** host-based routing, in-memory caching, `ETag` / `304 Not Modified`
## Architecture
 
Three Go processes (one binary, three subcommands) on top of two stores: Postgres for metadata and the job queue, object storage for site content.
 
```mermaid
flowchart LR
    user([User in the dashboard])
    github([GitHub])
    visitor([Site visitor])
 
    subgraph launchgo [LaunchGo Pages]
        api["API<br/>auth, projects, webhooks<br/>writes and enqueues only"]
        worker["Worker<br/>download, hash, upload<br/>goroutines, retry, timeout"]
        serve["Serving<br/>host → deployment → blob<br/>LRU cache, ETag/304"]
    end
 
    pg[("Postgres<br/>users, projects, deployments,<br/>manifests, job queue")]
    r2[("Object storage<br/>Cloudflare R2 (VersityGW in dev)<br/>blobs/&lt;sha256&gt;")]
 
    user --> api
    github -- push webhook --> api
    worker -- download tarball --> github
    visitor --> serve
 
    api --> pg
    worker --> pg
    worker --> r2
    serve --> pg
    serve --> r2
```
 
| Component | Responsibility |
| --- | --- |
| `api` | GitHub OAuth login, sessions, project CRUD, GitHub webhooks, serves the React dashboard |
| `worker` | Pulls jobs from the queue, downloads the commit, uploads new blobs, writes the manifest |
| `serve` | Resolves `Host` to a deployment, the request path to a blob, and streams it back |
 
## How a deploy works
 
```mermaid
sequenceDiagram
    autonumber
    participant GH as GitHub
    participant API as API
    participant DB as Postgres
    participant W as Worker
    participant S as Object storage
 
    GH->>API: POST /webhooks/github (push)
    API->>API: Verify X-Hub-Signature-256 (HMAC-SHA256)
    API->>DB: Insert delivery ID (skip if already seen)
    API->>DB: Create deployment + job (one transaction)
    API-->>GH: 202 Accepted
 
    W->>DB: Claim job (FOR UPDATE SKIP LOCKED + lease)
    W->>GH: Download commit tarball (installation token)
    W->>W: Extract safely, hash every file (SHA-256)
    W->>S: Which blobs already exist?
    W->>S: Upload only new blobs (bounded concurrency)
    W->>DB: Write manifest, mark deployment ready
    W->>DB: Production branch? Point project to this deployment
```
 
Deployments are **immutable**. A rollback only moves the project's `active_deployment_id` pointer and invalidates the cache, so it takes effect instantly and copies nothing.
 
### Deployment lifecycle
 
```mermaid
stateDiagram-v2
    [*] --> queued: push received
    queued --> downloading: worker claims job
    downloading --> uploading: files extracted and hashed
    uploading --> ready: manifest written
    downloading --> queued: transient error (retry with backoff)
    uploading --> queued: transient error (retry with backoff)
    downloading --> failed: permanent error or retries exhausted
    uploading --> failed: permanent error or retries exhausted
    ready --> [*]
    failed --> [*]
```
 
## How serving works
 
```mermaid
flowchart TD
    req["GET /about<br/>Host: my-site.launchgo.ai"] --> host{"Resolve host"}
    host -- "my-site.launchgo.ai" --> active["Active deployment"]
    host -- "&lt;commit&gt;.my-site.launchgo.ai" --> preview["Preview deployment"]
    active --> path{"Resolve path in manifest"}
    preview --> path
    path -- "/about.html or /about/index.html" --> blob["Stream blob from storage<br/>ETag = blob hash"]
    path -- "no match" --> notfound["Site's 404.html or default 404"]
```
 
Host → deployment and manifest lookups are cached in memory and invalidated when a project's active deployment changes.
 
## Tech stack
 
| Layer | Choice |
| --- | --- |
| Language | Go (standard library `net/http`, `log/slog`) |
| Database | PostgreSQL, queries generated with [sqlc](https://sqlc.dev) on top of `pgx` |
| Object storage | Cloudflare R2 (S3 API); VersityGW (POSIX backend) for local development |
| Auth | GitHub App (user OAuth for login, installation tokens for repository access) |
| Dashboard | React single-page app, served by the API on the same origin |
| Billing | Stripe Checkout and webhooks (planned) |
| Hosting | Railway |
 
## Security notes
 
- Sessions use a random 32-byte token in a `__Host-` cookie (`HttpOnly`, `Secure`, `SameSite=Lax`). Only the SHA-256 hash of the token is stored.
- The dashboard lives on `app.launchgo.ai` and user sites on `*.launchgo.ai`. The host-only `__Host-` cookie means user sites cannot read or overwrite dashboard sessions.
- Every project query is scoped to its owner to prevent IDOR.
- Webhooks are verified with HMAC-SHA256 using a constant-time comparison, and each delivery is processed at most once.
- Tarball extraction rejects path traversal (`../`) and enforces limits on file count, file size, and total size.
- Secrets are read from environment variables only and never committed.
## Roadmap
 
- [x] **Phase 0 — Skeleton:** repository layout, `docker-compose` (Postgres + VersityGW), Makefile, sqlc, CI
- [ ] **Phase 1 — Storage and local deploy:** `BlobStore` interface, deploy a local folder from the CLI, manifests
- [ ] **Phase 2 — Serving:** host-based routing, cached manifests, `ETag` / `304`, custom `404.html`
- [ ] **Phase 3 — GitHub login:** GitHub App OAuth, sessions, auth middleware
- [ ] **Phase 4 — Projects, webhooks, and the queue:** push-to-deploy end to end
- [ ] **Phase 5 — Visible deploys:** deployment list, live logs (SSE), promote and rollback, previews
- [ ] **Phase 6 — Billing:** Stripe Checkout, idempotent webhooks, free-plan limits
- [ ] **Phase 7 — Builds:** run `npm run build` in a disposable, resource-limited container
## Out of scope (for now)
 
Custom domains, edge caching/CDN, serverless functions, and multi-region deployments.
 
## Local development
 
Instructions will land with Phase 0. The goal is a single command:
 
```bash
make up    # Postgres + VersityGW + LaunchGo Pages
```
 
## License
 
[MIT](LICENSE)
 