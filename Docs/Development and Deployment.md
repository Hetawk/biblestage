# Development and Deployment

This guide covers the repository's local development setup, application
architecture, environment configuration, and release deployment.

## Architecture

- The desktop app uses Tauri, Vue 3, TypeScript, and Tailwind CSS.
- A bundled Go sidecar owns local SQLite data and offline Bible-package access.
- The Go API serves the public Vue website and connects to PostgreSQL hosted
  outside Vercel.
- The website and API share `https://biblestage.ekddigital.com`; API routes use
  `/api/v1`.
- Presentation backgrounds are bundled locally so they remain available
  offline.

## Prerequisites

- Node.js 22 for the frontend and desktop app.
- Go 1.27.4 or newer for the API and sidecar.
- Rust and the platform build tools required by Tauri for desktop packaging.

## Local development

Build and test the public website:

```sh
cd backend/site
npm ci
npm test
npm run build
```

Run the API from a second terminal:

```sh
cd backend
go run ./cmd/api
```

Run the desktop interface:

```sh
cd app/apps/desktop
npm ci
npm test
npm run dev
```

To run the native desktop shell, start the API as needed and run
`npm run tauri dev` from `app/apps/desktop`. Tauri's build commands compile and
bundle the Go sidecar automatically. To build the sidecar separately, run
`npm run sidecar:build` from that directory.

The API listens on `127.0.0.1:8787` by default. The desktop app uses
`VITE_API_BASE_URL` when set; otherwise it uses the local API in development
and `https://biblestage.ekddigital.com/api/v1` in production.

## Configuration and local data

The Go API reads these environment variables:

- `DATABASE_URL` — PostgreSQL connection string.
- `YOUVERSION_API_KEY` — server-side provider key.
- `YOUVERSION_API_URL` — optional provider URL override.
- `BIBLE_PUBLIC_DOMAIN_API_URL` — public-domain Bible API URL; defaults to
  `https://bible-api.com`.
- `API_ADDR` and `PORT` — optional listen-address settings.

Keep secret values out of the repository and client applications.

Installed Bible packages are stored as local SQLite `.biblepkg` files. The
desktop sidecar keeps its registry at `BibleStage/biblestage.sqlite` under the
operating system's configuration directory, with Bible packages in
`BibleStage/bibles/`. Passage lookup and chapter-specific verse selection can
use installed packages without the cloud API. KJV package installation
requires users to confirm that the edition is lawful in their territory;
provider access does not grant redistribution rights.

## Deploy the website and API to Vercel

1. Import `Hetawk/biblestage` and set the Vercel project root to `backend`,
   where `go.mod` and `vercel.json` live.
2. Keep the Go Framework Preset. The `sh ./build.sh` build command builds the
   Vue/TypeScript/Tailwind website and embeds its static files in the Go
   service. The Go runtime is currently Beta.
3. Configure `DATABASE_URL` and `YOUVERSION_API_KEY` as encrypted project
   environment variables. Add `YOUVERSION_API_URL` only when overriding the
   provider default.
4. Deploy, verify the website routes (`/`, `/downloads`, `/docs`, `/terms`,
   `/privacy`, and `/support`) and `/api/v1/health`, then attach
   `https://biblestage.ekddigital.com` as the custom domain.

The API listens on Vercel's supplied `PORT` unless `API_ADDR` is set. The
existing PostgreSQL database remains on its VPS; configure secure connectivity,
TLS, and firewall access for the deployed API. Deployment does not configure
the database, firewall, or domain automatically.

## Desktop releases

Pushing a `v*` tag starts the
[desktop release workflow](../.github/workflows/desktop-release.yml). It builds
separate macOS Apple Silicon and Intel DMG installers, a Windows x64 installer,
and Linux x64 and ARM64 AppImages. It also publishes updater signatures, a
`latest.json` update manifest, and `SHA256SUMS.txt` to GitHub Releases. Linux
AppImages use Tauri's signed updater format and can update in-app. They are
built on Ubuntu 22.04 for broad compatibility; users may need to allow the
downloaded AppImage to execute. The app icon bundle includes macOS `.icns`,
Windows `.ico`, and PNG assets for Linux.

In-app updates are verified with the Tauri updater key; its private key is kept
out of the repository and supplied to GitHub Actions as
`TAURI_SIGNING_PRIVATE_KEY`. Keep the local backup of that key secure. These
updater signatures are separate from Apple Developer ID and Windows
Authenticode signing; the macOS and Windows installers may still show an
operating-system security prompt.

The first release with updater support requires a one-time manual installation
for users on earlier builds. After that, users can opt into automatic update
checks at first launch, change the preference in About, review the available
version and compact in-app progress, and restart when ready. The signed update
bundle downloads and installs through the app; users do not need to find or open
a separate installer file. Checks do not automatically download or install
updates. Before the first updater-enabled release publishes `latest.json`, the
app reports that update information is not available yet instead of showing a
download error.

## Project conventions

- Keep Vue views, feature components, API services, and TypeScript types in
  focused modules.
- Use Tailwind CSS utilities and shared design tokens for desktop and web UI;
  keep global CSS limited to resets, tokens, and renderer-specific rules.
- Preserve the original artwork aspect ratio. The desktop UI uses its
  optimized PNG copy, while Tauri packages platform-sized native icons
  separately.
- Keep Focus mode within the current app window; it is a layout change, not a
  native full-screen request.
- Fit reader text to the available panel height and preserve scrolling as a
  fallback when content cannot fit at the readable minimum.
- Keep Scripture readable and adjustable. Backgrounds and gradients must work
  locally and maintain strong text contrast.
- The repository license covers project code and documentation owned by EKD
  Digital, not Bible text or third-party components and media. Check those
  licenses separately.
