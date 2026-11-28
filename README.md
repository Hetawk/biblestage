# BibleStage

BibleStage is free-to-use, source-available Bible presentation software for
preparing Scripture, navigating Bible translations, and projecting passages
live on macOS and Windows. It is distributed under the BibleStage Free Use and
No-Resale License. You may use, modify, and share the software for free,
including within a business, but you may not sell it or charge for access to
it.

Because this license restricts resale and paid access, it is not an
OSI-approved open-source license. Review the terms before use; they have not
been reviewed by legal counsel.
The stack is a modular Vue 3/TypeScript desktop app styled with Tailwind, a Go
backend, local SQLite for offline desktop data, and PostgreSQL for cloud
services. PostgreSQL remains on the existing VPS; Vercel hosts the Go API and
the public site, not the database. The production origin is
`https://biblestage.ekddigital.com`.

The public product website for this same domain is implemented in
`backend/site`: landing page `/`, downloads `/downloads`, documentation
`/docs`, and legal and support pages. Its modular Vue 3/TypeScript/Tailwind
source builds into the existing Go service. Desktop installers are distributed
through GitHub Releases with SHA-256 checksums. Bible text packages are
separate and offered only when redistribution rights are confirmed.

## Development

The Go backend requires Go 1.27.4 or newer.

The Go API reads `DATABASE_URL`, `YOUVERSION_API_KEY`, and optionally
`YOUVERSION_API_URL`, `BIBLE_PUBLIC_DOMAIN_API_URL`, `API_ADDR` and Vercel's
`PORT` from the process environment. `BIBLE_PUBLIC_DOMAIN_API_URL` defaults to
`https://bible-api.com`; the KJV default requires network access unless a KJV
package is installed. WEBP and KJV packages can be downloaded from eBible.org
by the desktop app; KJV installation requires the user to confirm the edition
is lawful in their territory. Installed packages are stored as local SQLite
`.biblepkg` files and remain readable offline. Passage lookup and
chapter-specific verse selection use installed packages without contacting the
cloud API. Online chapter indexes use
`/api/v1/bible/chapters/{book}/{chapter}/verses`; deploy the backend change
before relying on that endpoint in production. Presentation backgrounds are
bundled locally and do not load from an image API. For local development the
API also loads `bible/.env` without printing its values.

Start the API:

```sh
cd backend/site
npm install
npm run build

cd ../..
cd backend
go run ./cmd/api
```

For frontend development with Vite hot reload, run `npm run dev` from
`backend/site` (port `1422`). To serve the built pages through the Go API,
build the site first as shown above.

In another terminal, start the desktop UI:

```sh
cd app/apps/desktop
npm install
npm run dev
```

Run the desktop shell with `npm run tauri dev`. Start the API as well when
testing online translations; installed packages do not depend on it.
Tauri dev/build commands automatically compile and bundle the Go sidecar. The
sidecar owns local SQLite package installation and offline reading; installed
Bible content does not require the cloud API. To build the sidecar separately,
run `npm run sidecar:build` from `app/apps/desktop`.

The API listens on `127.0.0.1:8787` by default. It exposes a health endpoint,
translation listing, and passage lookup endpoints under `/api/v1`. The desktop
uses `VITE_API_BASE_URL` when set; otherwise it uses the local API in development
and `https://biblestage.ekddigital.com/api/v1` in production.

## Deploy the backend to Vercel

1. Import `Hetawk/biblestage` into Vercel and set the project root directory to
   `backend` (where `go.mod` and `vercel.json` live).
2. Keep the Go Framework Preset. The Vercel build command `sh ./build.sh`
   installs and builds the Vue/TypeScript/Tailwind site, then compiles the Go
   server with those static assets embedded. The Go runtime is currently Beta;
   the API listens on Vercel's supplied `PORT` unless `API_ADDR` is explicitly
   set.
3. Add `DATABASE_URL` (the connection string for PostgreSQL on your VPS) and
   `YOUVERSION_API_KEY` as encrypted project environment variables. Add
   `YOUVERSION_API_URL` only when overriding the default. No Vercel database is
   used. Do not put secret values in GitHub or this repository.
4. Deploy, verify `/`, `/downloads`, `/docs`, `/terms`, `/privacy`, `/support`, and
   `/api/v1/health`, then attach `https://biblestage.ekddigital.com` as the
   project's custom domain.

The public website and API use the same Go service and origin. The `/api/v1/*`
routes remain owned by the API; other web routes serve the Vue application.
No separate Vercel project or Vercel Services configuration is required.

Ensure the VPS PostgreSQL service permits secure connections from the deployed
API, with TLS and firewall rules appropriate to your Vercel egress setup. This
repository does not deploy to Vercel automatically or configure the
database/domain for you.

The local SQLite database is owned by the bundled desktop sidecar and is
separate from the cloud PostgreSQL database. The sidecar stores its registry at
`BibleStage/biblestage.sqlite` under the operating-system configuration
directory, with installed `.biblepkg` databases under `BibleStage/bibles/`.
Presentation and library repositories beyond the Bible package workflow are
being built in later steps.

## Project conventions

- Keep Vue views, feature components, API services and TypeScript types in
  focused modules; avoid putting feature logic into the root app component.
- Use Tailwind CSS utilities and shared design tokens throughout desktop and
  web UI. Keep global CSS limited to resets, tokens and renderer-specific rules.
- Use the supplied PNG in app UI/preview, the supplied ICO as the browser
  favicon, and generated platform-sized Tauri icons for desktop packages.
- Keep scripture large and adjustable; background and CSS-gradient theme
  choices must remain local/offline and maintain strong text contrast.
- Presentation content and bundled background assets must remain usable offline.
- The repository's `LICENSE` covers project code and documentation owned by
  EKD Digital, not Bible text or third-party components/media; verify those
  licences separately.

The requirements and architecture source of truth is
[`Docs/BibleStage Project Documentation Pack.md`](./Docs/BibleStage%20Project%20Documentation%20Pack.md).
