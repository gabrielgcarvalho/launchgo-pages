CLAUDE.md
Product

LaunchGo Pages is a Cloudflare Pages–style static site host written in Go. Users sign in with GitHub, create a project linked to a repository, and every push becomes an immutable deployment:

production branch → https://<project>.launchgo.ai
other branches → https://<commit>.<project>.launchgo.ai (preview)
instant rollback to any previous deployment

It is an open-source portfolio project (MIT). The goal is a system small enough to explain line by line. Out of scope for v1: AI generation, custom domains, serverless functions, multi-region.

How we work
Implementation is interactive: the owner is learning Go through this project. Discuss the design of a phase first, then write small, explained increments. Do not implement ahead of the current phase.
Code from the old private LaunchGo repo can be reused, but it must be rewritten and refactored, not copied as is.
The phase plan and the current status live in README.md#roadmap.
Architecture decisions
One Go binary, three subcommands: api (auth, projects, webhooks, serves the React dashboard), worker (deploy jobs), serve (site serving).
Postgres for metadata and the job queue (SELECT … FOR UPDATE SKIP LOCKED + leases). No Redis or Kafka.
sqlc + pgx for data access. SQL lives in .sql files; versioned migrations.
Object storage: Cloudflare R2 via the S3 API; VersityGW (POSIX backend) locally. Content-addressed blobs at blobs/<sha256>, so a deploy only uploads new files.
Immutable deployments: a deployment never changes after ready. Rollback = move projects.active_deployment_id.
Auth: one GitHub App. User OAuth for login; installation tokens (1h) for repository access and push webhooks. No Clerk, no passwords.
Sessions: random 32-byte token in a __Host- cookie (HttpOnly, Secure, SameSite=Lax); only its SHA-256 is stored.
Domains: dashboard and API on app.launchgo.ai (same origin, no CORS); user sites on *.launchgo.ai.
Deploys: the worker downloads the commit tarball through the GitHub API (no git clone), extracts it safely, hashes files, and uploads with bounded concurrency (errgroup + SetLimit). Retries use exponential backoff with jitter for transient errors only.
Serving: Host → deployment → manifest path → blob, with an in-memory cache invalidated on promote, and ETag = blob hash.
Routing logic is a pure package (no I/O): given a host, a path and a manifest, it returns the blob to serve. The native serve process uses it first. A later phase can compile the same package to WASM for a Cloudflare Workers edge router (reads from KV + R2), as the old repo's edge/ did.
Hosting: Railway for the Go services and Postgres.
Dashboard: React SPA built to static files and served by api.
Code rules
Go 1.27 (go 1.27 in go.mod). Use current idioms; don't write workarounds for older versions.
Standard library first: net/http routing with method and path patterns, log/slog, context.
context.Context is the first parameter of every service, store and adapter function.
Handlers parse, call a service, and format the response. No business logic in handlers.
Every project query is scoped to its owner (prevents IDOR).
Explicit timeouts on every HTTP client and job.
Errors as JSON: {"error": {"code": "...", "message": "..."}}.
Secrets only from environment variables. Never commit them.
Tests next to the code; use httptest for handlers.