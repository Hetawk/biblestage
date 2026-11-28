# BibleStage: Project Documentation Pack

*Product name: BibleStage (decided). Version 1.0 draft. Cross-platform, offline-first Bible presentation and church media platform.*

## 0. How to use this pack

This pack is the source of truth for building the application with Cursor, Claude Code, Copilot or any other coding agent. Each document has one job, so an agent can be given only the documents relevant to the task at hand. Requirements carry stable IDs (for example `FR-BIB-03`) so tasks, tests and commits can reference them.

**Priority labels:** `MVP` = required for first release. `P1` = next release. `P2` = later.

| # | Document | Purpose |
| --- | --- | --- |
| 01 | Project Overview and Decisions | Vision, scope, users, locked decisions, open questions |
| 02 | Software Requirements (SRS) | Functional and non-functional requirements with IDs |
| 03 | System Architecture | Desktop, sidecar, cloud, web; how the parts talk |
| 04 | Database Design | SQLite (desktop) and PostgreSQL (cloud) schemas |
| 05 | Backend (Go) | Module layout, interfaces, conventions |
| 06 | Frontend (Vue 3) | App structure, state, shared renderer |
| 07 | Bible Providers and Packages | YouVersion, ESV, public domain sources, package format, licensing registry |
| 08 | Presentation Engine and Multi-Monitor | Output windows, show/hide/freeze, stage display |
| 09 | UI/UX Design System | Layout, tokens, screens |
| 10 | API Reference | REST endpoints and sidecar IPC |
| 11 | Security, Licensing, Offline and Sync | Credentials, integrity, conflict handling |
| 12 | Testing, Deployment and Roadmap | QA, CI/CD, release phases, build order for agents |

Documents 03 to 12 follow in the next tabs of this project.

---

## 01. Project Overview and Decisions

### 1.1 Vision

Build a modern Bible presentation platform for individuals, study groups, churches, educators, and other organizations. It should work across **Windows, macOS and Linux**, keep core reading and presentation workflows available **without internet access**, and improve on BibleShow's operator workflows without copying its design.

### 1.2 What we learned from BibleShow

BibleShow's operating flow centres on: choosing a Bible version and passage, a **preview vs. display** split, multiple Bible versions shown together, text browsing, themes and backgrounds, display windows, NDI and data-file output, program lists (saved service sequences), verse history, AutoPlay, keyboard shortcuts and Bible module management. Workflows we must preserve: **freeze** the live screen while preparing the next passage, separate display configurations, synchronized translations, and automatic scripture playlists.

We will re-read the official operation page while writing document 08 and tick off every feature against it.

### 1.3 Differentiators

1. Cross-platform from day one (one codebase).
2. Offline-first: live presentation never touches the network.
3. Provider-independent Bible library: any licensed translation can become a local package.
4. Visual theme studio with video and gradient backgrounds, reusable and shareable.
5. Independent output windows (audience, stage, future OBS browser source).
6. Keyboard-first operator workspace with a clear Preview vs. Live distinction.

### 1.4 Target users

| Persona | Needs |
| --- | --- |
| Media operator | Speed, no surprises, instant next/prev, freeze, clear Live indicator |
| Pastor / teacher | Prepare a sermon's passages ahead of time, save and reuse |
| Worship leader | Songs with sections, quick reordering |
| Church admin | Manage accounts, themes, licences, backups |
| Individual user | Simple reader and presenter for small groups |

### 1.5 Scope

**In scope (MVP):** desktop app (Tauri 2 + Vue 3 + local Go sidecar + SQLite), Bible reader, translation library with offline packages, presentation engine, multi-monitor output, theme studio, presentation history, service programmes.

**P1:** songs and lyrics, cloud accounts, sync, web administration, stage monitor extras, and a public product website with downloads and legal/support pages.

**P2:** OBS browser source, NDI, remote control, community theme library.

**Out of scope for now:** a full web version with live projection, mobile apps, video editing. The planned public website is informational and for downloads; it is not the full presentation app.

**Project policy:** BibleStage is free to use, modify, and share under its custom Free Use and No-Resale License. Users may use the software within a business, but may not sell it, bundle it as a paid product, or charge for access. This restriction means the project is source-available, not OSI-approved open source; the custom terms require legal review before release.

### 1.6 Locked decisions

| # | Decision | Reason |
| --- | --- | --- |
| D1 | Go owns business logic; Vue owns UI; Tauri's Rust layer only handles native shell tasks (windows, hotkeys, tray, updater). | Keeps the Rust surface tiny. |
| D2 | Desktop bundles a **local Go sidecar** with SQLite. | Presentation works with no VPS or internet. |
| D3 | PostgreSQL remains hosted on the user's existing VPS and is accessed only by the Go API. | Preserve the existing database and keep credentials server-side; do not provision a Vercel database. |
| D4 | **Vercel hosts the Go API** at the production backend domain; the API uses Vercel's Go runtime and reads its listening port from `PORT`. | Deploy from GitHub without moving the existing database; validate the Go runtime's beta status and project limits. |
| D5 | Bible content comes through a **provider-independent interface**; every translation has an internal ID. | No redesign when providers change. |
| D6 | **YouVersion is the primary online provider**, with the key held server-side only (`X-YVP-App-Key`). | Largest catalogue; key never ships in the client. |
| D7 | **Offline packages are only created or downloaded when a licence permits it.** API access does not imply download rights. | Legal compliance. |
| D8 | The project is free to use and share under the custom Free Use and No-Resale License; resale and paid access are prohibited. | Keep the software freely accessible while allowing free modification and redistribution. |
| D9 | The production backend base URL is `https://biblestage.ekddigital.com`; the versioned API is under `/api/v1`. | Single documented backend origin for clients and deployment. |
| D10 | Tailwind CSS is the styling system for desktop and future web UI; shared design tokens and small global rules live in CSS. | Consistent styling workflow and responsive design. |
| D11 | Keep UI, API clients, domain types, state and reusable components in focused modules; avoid monolithic application files. | Easier review, testing and future feature work. |
| D12 | KJV (`bibleapi:kjv`) is the default English translation. Route it through the public-domain provider when online; never silently replace it with another version. | Matches the project's default-version requirement while keeping provider licensing explicit. |
| D13 | Build a public-facing product website in this repository. Serve its landing page at `https://biblestage.ekddigital.com/`, downloads at `/downloads`, documentation at `/docs`, and legal/support pages on the same origin; keep the Go API under `/api/v1`. | One memorable public link while protecting existing backend routes. Hosting and routing changes must be validated before launch. |
| D14 | Build the public pages as a modular Vue 3/TypeScript/Tailwind package under `backend/site`, then embed its production bundle in the existing Go API service. Keep the Vercel project root at `backend`. | Preserves one deployment and domain without Vercel Services or a second project; existing API routes remain intact. |
| D15 | Describe BibleStage for individuals, study groups, churches, educators, and organizations; do not imply that it is only for church use. | Keep product positioning consistent with the software's broader audience. |
| D16 | Installed, rights-cleared Bible packages are the primary source for passage reading and browsing; online APIs supplement the library and are never required to read installed text. | Keep reading and presentation available when the network or provider API is unavailable. |
| D17 | Use EKD Digital's official tagline exactly: “Building a Better World Through KINGDOM Principles.” | Keep company references consistent with the EKD Digital codebase and brand. |
| D18 | Bundle approved presentation backgrounds as optimized local assets. The app must not request background images from an API or remote URL; retain photographer, source ID, and licence details in the asset registry. | Keep presentations available offline and avoid image latency or broken remote links. |
| D19 | Keep installed Bible text and user data on-device in SQLite packages and the local SQLite registry; use remote PostgreSQL for catalogue, licence, entitlement, and package-delivery metadata only. | Separate offline operation and private content from cloud metadata; never sync Bible text unless its licence explicitly permits it. |
| D20 | Treat API access, each edition's license agreement, and the software's no-resale license as separate grants. Offer local downloads only within the exact edition license's scope. | Avoid assuming that free software distribution or access through another app settles offline storage and redistribution rights. |
| D21 | Public setup and operating guides use screenshots from the actual app, with focused crops or callouts when they clarify a step; use accurate alt text, short captions, and distinguish implemented from planned features. | Make instructions actionable without cluttering the guide with capture-tool details or presenting mockups as fact. |
| D22 | Keep the desktop sidebar compact by default and let users expand it; the workspace should use the available window width rather than a narrow centered canvas. | Preserve room for passage preparation and preview controls. |
| D23 | Provide a focus mode that hides navigation and the app header while expanding the workspace inside the existing app window; do not move users into a separate operating-system full-screen space, and always offer an obvious way to exit. | Let users concentrate on the Bible reader and presentation preview without losing their current window or workspace. |
| D24 | Offer book, chapter, and verse selectors alongside free-form USFM reference entry. Selector changes update the reference; typed queries remain supported. | Make passage lookup usable both by browsing and direct search. |
| D25 | The YouVersion Platform requires developers to accept license agreements for the Bible versions they use. Verify each agreement's permitted uses before adding local storage or package distribution; do not infer those rights from the consumer app. | Base Bible text delivery on the edition-specific grant, not assumptions about whether the app charges users. |
| D26 | Show +86 18506832159 as both a phone and WhatsApp contact, while retaining the existing Liberia phone contact. | Keep published contact channels consistent. |

### 1.7 Important correction about "download any popular version"

The goal of letting users download NIV, KJV, NLT, ESV and others and switch freely is **achievable in the architecture**, but the *content* depends on licences:

- **Candidates for offline use:** KJV, WEB, ASV, BSB and other public-domain or openly licensed texts. Verify the exact edition, source terms, territory and redistribution rights before bundling; API availability alone does not grant distribution rights.
- **Preferred English catalogue order when available:** KJV, ESV, NIV, NLT, BSB, then remaining available translations in provider order. This is a display preference, not a licence grant: do not show ESV, NIV, NLT, or any other unavailable or unauthorized version as accessible.
- **Copyrighted (NIV, NLT, ESV, NKJV, NASB, CSB and similar):** require a publisher licence or an authorised distributor agreement before we can ship an offline package. Until then they appear in the catalogue as **Online only** (if the provider API grants access) or **Licence required**.
- **Alternative path:** let users import a package they legitimately own (for example from Bible software they have purchased) through a validated import, where the publisher's terms allow it.

The UI must never imply a translation is downloadable unless the registry says so.

### 1.8 Provider notes carried over from your integration research

The provider table you supplied (from the CareSphere project) is a useful template. Facts to reuse and constraints to design around:

- **YouVersion Platform API** at `https://api.youversion.com/v1`, key in `X-YVP-App-Key`. Endpoints used there: translation list (`GET /bibles`), books (`GET /bibles/{id}/books`), passages (`GET /bibles/{id}/passages/{USFM}`). Translation IDs are **numeric**; BSB is `3034`. Access to other IDs depends on publisher licences accepted for the registered app, and unlicensed IDs return forbidden.
- **Text search is not available** through that key. So full-text search must be **local**, built from installed packages (SQLite FTS5), and is unavailable for online-only translations.
- **bible-api.com** currently lists KJV (`kjv`) and labels its translation note "Public Domain"; its published page says the service is available for anyone to use. The docs reviewed do not specify a rate limit or uptime guarantee. YLT was removed from its list after the operator could not verify its rights, so BibleStage must not rely on that source for YLT.
- The desktop client uses `bibleapi:kjv` as the default translation and the API normalizes USFM references using the same tested mapping approach used by CareSphere. The current KJV lookup is online-only; offline KJV packages remain subject to package work and provenance checks.
- **Crossway ESV API** at `https://api.esv.org/v3` with `Authorization: Token <key>`. Crossway's terms restrict caching and storage, so ESV is **online-only** unless a separate licence is agreed.
- Caching policy from that project is a good starting point: translation lists 30 days, passages 7 days, but cache **only where terms allow**.
- Keep a per-translation **internal ID** (for example `kjv`, `bsb`, `yvp:3034`, `esv`) and map to provider IDs in the registry.

### 1.9 Open questions to settle before coding

1. **Distribution:** desktop only; desktop plus web administration; or desktop plus a full web app? *Recommendation: desktop plus web administration.*
2. **Outputs:** two initially (audience plus stage) or up to four? *Recommendation: design for N, ship two.*
3. **Accounts:** individual only, church/organisation, or both? *Recommendation: individual accounts first with the schema ready for organisations.*
4. **Licensing path:** will you pursue publisher agreements (for NIV, NLT, etc.) or rely on public-domain packages at launch? This decides the first offline library.
5. **Vercel-to-VPS database connectivity:** confirm the VPS PostgreSQL service accepts secure connections from the deployed API, with TLS and firewall rules appropriate to the Vercel egress setup. No Vercel database is used.

---

## 02. Software Requirements Specification (SRS)

### 2.1 Purpose and conventions

This SRS defines what the system must do. "Shall" means mandatory. Each requirement has an ID and a priority. Acceptance criteria are in section 2.8.

Naming conventions: use concise, descriptive kebab-case for route and feature-directory names; follow framework conventions for source files and symbols (PascalCase components/types, camelCase functions/variables). Use established abbreviations only, and do not rename stable public routes solely to make them shorter.

### 2.2 Operating environment

- Windows 10/11, macOS (current and previous two major releases), mainstream Linux (Ubuntu LTS, Fedora, Debian) on x64; Apple Silicon and Windows/Linux ARM as P1.
- Displays: one to four monitors, mixed resolutions and aspect ratios (16:9, 16:10, 4:3, 21:9).
- Network optional for all live operation.

### 2.3 Functional requirements: Bible

| ID | Requirement | Pri |
| --- | --- | --- |
| FR-BIB-01 | Browse all 66 books, chapters and verses of any installed or accessible translation. | MVP |
| FR-BIB-02 | Quick reference entry with autocomplete and abbreviations (for example `jn 3:16-18`, `1co13`). | MVP |
| FR-BIB-03 | Previous/next verse and chapter navigation with one key. | MVP |
| FR-BIB-04 | Switch the active translation without restarting. | MVP |
| FR-BIB-05 | Show 2 to 4 translations in a side-by-side or stacked parallel layout, with synchronized reference navigation. | MVP |
| FR-BIB-06 | Local full-text search (words, phrases, within a book or testament) across installed packages using an offline index. | MVP |
| FR-BIB-07 | Browse a passage by book, chapter, and verse, or enter a USFM reference directly; both paths use the same passage lookup. | MVP |
| FR-BIB-07 | Open any search result in the reader or send it straight to the preview. | MVP |
| FR-BIB-08 | Versification handling so verse numbers map correctly between translations that differ. | P1 |
| FR-BIB-09 | Cross-references and word lookups where licensed data exists. | P2 |
| FR-BIB-10 | Provide book/chapter/verse selectors, quick context navigation, adjacent-verse or chapter browsing, and adjustable browser text size. | P1 |
| FR-BIB-11 | Local search supports book-range filters and optional accent-insensitive matching. Wildcards are `?` (one character), `*` (any sequence), `<term` (word-prefix match) and `term>` (word-suffix match). | P1 |
| FR-BIB-12 | Provide a visible text-size control so readers can enlarge or reduce Bible text without changing the source text or passage. | MVP |
| FR-BIB-13 | For an installed translation, let users choose a version, book, chapter, and verse; show the chapter text and let them select a verse or range for the reader, preview, or presentation list without an API request. | MVP |
| FR-BIB-14 | Let users add another installed or online-available translation in a selected language and keep its passage reference synchronized with the primary translation; show clear availability and licensing status. | MVP |

### 2.4 Functional requirements: Bible Library and packages

| ID | Requirement | Pri |
| --- | --- | --- |
| FR-LIB-01 | Catalogue of translations from all providers, searchable by name, abbreviation and language. | MVP |
| FR-LIB-02 | Each entry shows status: **Installed**, **Available to download**, **Online only**, **Licence required**. | MVP |
| FR-LIB-03 | Show description, copyright text, package size and licence summary before download. | MVP |
| FR-LIB-04 | Download an authorised package with progress, pause/resume and checksum verification. | MVP |
| FR-LIB-05 | Install a package from a local file after signature/checksum and schema validation. | MVP |
| FR-LIB-06 | Update and remove installed packages; removal never deletes user presentations. | MVP |
| FR-LIB-07 | Use KJV as the factory-default translation and allow a per-presentation translation override. | MVP |
| FR-LIB-08 | Licensing registry: provider, permitted uses, offline allowed, redistribution limits, required attribution. | MVP |
| FR-LIB-09 | Required copyright and attribution lines are shown or available on output where the licence demands. | MVP |
| FR-LIB-10 | Provider capability flags (search, offline, passages, parallel) drive what the UI offers. | MVP |

### 2.5 Functional requirements: Presentation

| ID | Requirement | Pri |
| --- | --- | --- |
| FR-PRS-01 | Separate **Preview** and **Live** panes; nothing reaches the audience until the operator sends it. | MVP |
| FR-PRS-02 | Show, hide (blank) and **freeze** live output while preparing the next item. | MVP |
| FR-PRS-03 | Next/previous slide or verse group, with auto-split of long passages to fit the screen by font size and theme. | MVP |
| FR-PRS-04 | Reference line and translation label, configurable per theme. | MVP |
| FR-PRS-05 | Parallel translation layouts (columns or stacked). | MVP |
| FR-PRS-06 | Configurable transitions (cut, fade, slide) with duration. | MVP |
| FR-PRS-07 | Presentations: create, add passages/verses/songs/notes, reorder, save, duplicate, delete, import/export. | MVP |
| FR-PRS-08 | **AutoPlay:** manually build or load/save playlists; preview, play/pause, stop/hide, skip and loop; configure timing, transitions, slide appearance and progress indicator. | P1 |
| FR-PRS-09 | Verse history is available for the current session; persistent searchable history and retention preferences are supported. | MVP (session), P1 (persistent preferences) |
| FR-PRS-10 | Lower-third and transparent-background output mode. | P1 |
| FR-PRS-11 | Announcements and plain text/image slides. | P1 |
| FR-PRS-12 | Capture the current rendered output as a PNG still image. | P1 |
| FR-PRS-13 | Allow an operator to choose whether AutoPlay starts automatically with the application. | P2 |
| FR-PRS-14 | Automatically fit slide text to the combined word count of all displayed translations, retain a readable minimum size, and allow manual adjustment. | MVP |

### 2.6 Functional requirements: displays, themes, songs, services, shortcuts, sync

| ID | Requirement | Pri |
| --- | --- | --- |
| FR-DSP-01 | Detect displays (position, size, scale factor, refresh) and react to hot-plug. | MVP |
| FR-DSP-02 | Assign each output role (audience, stage, spare) to a display; remember per machine. | MVP |
| FR-DSP-03 | Open dedicated full-screen output windows with no OS chrome, cursor hidden. | MVP |
| FR-DSP-04 | If a monitor disconnects, outputs fail safe (hold last frame or blank, configurable) and recover on reconnect without operator action beyond confirmation. | MVP |
| FR-DSP-05 | Different themes and aspect-ratio handling per output. | MVP |
| FR-DSP-06 | Stage monitor: current item, next item, clock, timer/countdown, operator notes. | P1 |
| FR-DSP-07 | Configure up to four independent outputs, each with a source (scripture or another output) and one or more enabled destinations. | P1 |
| FR-DSP-08 | Optional data-file output exposes the current reference, text, translation and attribution as XML plus a PNG still, subject to the translation licence. | P2 |
| FR-DSP-09 | Monitor preview can show the prepared scripture or mirror an active display and reports the state of each enabled output. | P1 |
| FR-DSP-10 | General display settings cover target monitor, aspect/layout, transition and copyright/attribution visibility and duration. | P1 |
| FR-THM-01 | Built-in themes plus custom themes: backgrounds (colour, gradient, image, looping video), font, size, weight, colour, alignment, margins, outline, shadow, line spacing. | MVP |
| FR-THM-02 | Live preview of theme edits on a sample slide. | MVP |
| FR-THM-03 | Save, duplicate, rename, delete, import and export themes as portable files. | MVP |
| FR-THM-04 | Theme assignment at default, presentation and item levels. | P1 |
| FR-THM-05 | Theme gallery supports filtering, arranging cards, and warning before discarding unsaved changes. | P1 |
| FR-THM-06 | Built-in background assets are bundled locally for offline use; live slides never depend on a remote image URL. | MVP |
| FR-THM-07 | Choose a bundled image/vector background or a non-image solid/gradient background independently of scripture typography. | MVP |
| FR-THM-08 | Preview background and typography changes together; retain readable white scripture with a dark overlay or backing surface. | MVP |
| FR-THM-09 | Expand the locally bundled theme set with dark, nature-inspired, and celestial-style SVG and photographic backgrounds; optimize photos for 16:9 slides, validate scripture contrast, and record each asset's provenance and licence. | P1 |
| FR-THM-10 | Filter background choices by original artwork, photography, and gradients; show photo credit in the picker and keep all selected background files local to the app. | MVP |
| FR-LIB-11 | Filter the Bible library by language and installation status; allow a local display-name override without changing provider metadata. | P1 |
| FR-LIB-12 | Order available English translations KJV, ESV, NIV, NLT, BSB, then retain provider order for other entries; never add an unavailable version just to fill the preferred order. | MVP |
| FR-LIB-13 | Resolve passage reads from an installed local package without an API request; online-only editions remain clearly marked and require connectivity. | MVP |
| FR-LIB-14 | Never infer offline storage or redistribution rights from API access or a feature in another app; offer downloads only when the exact edition's licence permits them. | MVP |
| FR-SNG-01 | Song library: title, author, copyright, CCLI number (optional), sections (verse, chorus, bridge, tag), arrangement order, multi-language lyrics. | P1 |
| FR-SNG-02 | Quick song search and lyric auto-split into slides. | P1 |
| FR-SVC-01 | Service programmes made of ordered items (scripture, song, announcement, media, note); reusable templates. | MVP (scripture only), P1 (all types) |
| FR-SVC-02 | Run a programme sequentially with next/previous across items. | MVP |
| FR-SVC-03 | Program lists can be loaded, saved, cleared, reordered and navigated, with file import/export. | P1 |
| FR-PREF-01 | Operator preferences can show/hide and arrange workspace panels, persist layouts, and select an available UI language. | P1 |
| FR-PREF-02 | Browser preferences include font controls and a choice of full-chapter or limited-context reading view. | P1 |
| FR-PREF-03 | About and Support presents verified EKD Digital information, support contacts, license status, and a contact route for sponsorship or patronage; BibleStage does not process payments. | MVP |
| FR-PREF-04 | The primary sidebar remains visible while workspace content scrolls and can scroll independently when its navigation exceeds the viewport. | MVP |
| FR-PREF-05 | Start with a compact icon sidebar, allow expansion/collapse, and provide an exit-safe focus mode that hides navigation and app chrome while using the available screen. | MVP |
| FR-PREF-06 | Fit reader text to the available panel while preserving the requested presentation size; if the passage cannot fit at the readable minimum, keep it reachable by scrolling rather than clipping it. | MVP |
| FR-PREF-07 | Offer automatic update checks on first launch, allow the preference to be changed later, and notify users when a signed update is available. The user starts installation, sees download progress, and chooses when to restart. | MVP |
| FR-WEB-01 | Public landing page explains BibleStage's purpose, features, supported platforms, system requirements, license, and how to get started. | P1 |
| FR-WEB-02 | `/downloads` features the latest verified release and its release notes, recommends the visitor's detected platform, allows switching supported platforms, and lists prior releases with file sizes, checksums, and download links. | P1 |
| FR-WEB-03 | Publish Terms of Use, Privacy Policy, software license, and support/contact pages; obtain legal review for legal terms before launch. | P1 |
| FR-WEB-04 | Serve the public pages at the production domain root and `/downloads` while preserving all existing `/api/v1` endpoints. | P1 |
| FR-WEB-05 | List Bible version packages only when the exact text edition's redistribution rights are confirmed; show its version, language, license/attribution, and checksum. | P1 |
| FR-WEB-06 | Provide `/docs` with getting-started instructions, verified current workflows, shortcut availability, platform status, app screenshots, and a clear distinction between available and planned features. | P1 |
| FR-WEB-07 | Use task-focused screenshots in setup and operating guides; add a crop, highlight, or arrow when it helps locate a specific control, with accurate alt text and concise captions. | P1 |
| FR-KEY-01 | Configurable shortcuts; global hotkeys where the OS allows (on macOS and some Linux compositors this needs permissions). | MVP |
| FR-KEY-02 | Defaults: Next, Previous, Show/Hide, Freeze, Send preview to live, Focus reference box. | MVP |
| FR-KEY-03 | Provide discoverable defaults for help, reference search, programme list, preview/live, hide, freeze and previous/next navigation; avoid conflicting system shortcuts. | P1 |
| FR-KEY-04 | Offer a documented keyboard-first map for help, add/load/save programme, focus reference/search, preview/show/freeze, hide, Enter toggle, Escape stop/hide, PageUp/PageDown and programme navigation; all bindings remain configurable. | P1 |
| FR-SYN-01 | Sign in, register devices, sync settings, presentations, songs, themes and programmes. | P1 |
| FR-SYN-02 | Conflict detection, retry and resumable sync; offline queue. | P1 |
| FR-SYN-03 | Licensed Bible text syncs only where the licence allows; otherwise only metadata syncs. | P1 |
| FR-BAK-01 | Automatic local backups with one-click restore. | MVP |

### 2.7 Non-functional requirements

| ID | Requirement | Target |
| --- | --- | --- |
| NFR-01 | Offline: every MVP live feature works with no network. | 100% |
| NFR-02 | Passage retrieval from an installed package. | under 100 ms typical |
| NFR-03 | Operator action to visible Live change. | under 100 ms typical |
| NFR-04 | Output window opens. | under 2 s |
| NFR-05 | Local search over a full installed Bible. | under 300 ms typical |
| NFR-06 | No network requests during live presentation unless the operator triggers one. | enforced and tested |
| NFR-07 | Crash safety: unsaved presentation state is recoverable after a crash or power loss. | autosave every 5 s |
| NFR-08 | Accessibility: keyboard reachable UI, contrast ratios meeting WCAG AA in the operator UI, scalable UI text. | AA |
| NFR-09 | Installer size and memory footprint tracked per release. | budgets set in doc 12 |
| NFR-10 | Localisation-ready UI strings (English first). | i18n from day one |
| NFR-11 | Included presentation backgrounds are available offline, have recorded provenance/licence, and preserve scripture legibility. | No network dependency; WCAG AA text contrast |
| NFR-12 | Frontend features remain modular and strictly typed; Tailwind utilities and shared tokens are used consistently across desktop and web UI. | No monolithic feature component |
| NFR-13 | Supplied brand assets are used consistently: PNG in the interface and preview, ICO as the browser favicon, and generated platform-sized icons in desktop bundles. | Verify source/copy hashes and bundle icons |
| NFR-14 | Reader and scripture-output text sizing is adjustable with a visible, keyboard-accessible control. | Controls include readable values and clear min/max bounds |
| NFR-15 | Routes and module names are concise, descriptive and consistent; feature code stays modular with behavior tested at the owning boundary. | Naming and module conventions reviewed with each change |
| NFR-16 | Public web pages work on mobile and desktop, meet accessibility requirements, and do not expose secrets or unverified download/license claims. | Responsive, accessible, and reviewed before publication |

These are engineering targets to validate by testing, not measured guarantees.

### 2.8 Acceptance criteria for the MVP

1. Builds, installs and runs on Windows, macOS and Linux from one codebase.
2. Reference entry returns a passage from an installed package in under 100 ms on reference hardware.
3. A user can install at least three public-domain translations, switch between them, and use them with the network disabled.
4. Preview and Live are visibly distinct; freeze and hide work during a 60-minute soak test.
5. A second monitor shows the audience output full-screen; unplugging and replugging it recovers correctly.
6. Themes can be created, edited with live preview, exported and imported on another OS.
7. Presentation history survives restart; local backup restores to a clean install.
8. No provider key appears in the desktop bundle, logs or network traffic from the client.
9. A translation without a download licence cannot be downloaded through any UI path.
10. A fresh reader selects KJV, loads it using `bibleapi:kjv`, and reports provider errors without silently switching translations.
11. Slide text adapts to the combined primary and secondary passage length, keeps a minimum 16 px size, and remains manually adjustable.
12. About and Support shows verified company contacts and the sidebar remains usable while workspace content scrolls.
10. The desktop has a working local SQLite database with versioned migrations and passes the core local data flows with the network disabled.
11. Built-in image and CSS-gradient backgrounds render locally, remain selectable, and keep white scripture readable.
12. Readers can increase and decrease scripture text size from the reader and theme preview controls.

---

## 03. System Architecture

### 3.1 Three runtime environments

| Environment | Components | Responsibility |
| --- | --- | --- |
| Desktop (primary) | Tauri 2 shell, Vue 3 UI, Go sidecar, SQLite, local package and media storage | Everything needed to run a service, fully offline |
| Cloud (P1) | Go API on Vercel, existing VPS-hosted PostgreSQL database, background jobs, package distribution | Accounts, sync, backups, catalogue, YouVersion proxy |
| Public website (P1) | Vue 3/TypeScript/Tailwind app built into the Go API service on Vercel | Product information, verified downloads, legal and support pages |
| Web administration (later) | Separate authenticated web app | Accounts, organisation management and licence administration |

### 3.2 Desktop process model

1. **Tauri shell (Rust):** creates windows, detects monitors, registers global hotkeys, tray icon, auto-updater, launches and supervises the sidecar. No business logic.
2. **Vue UI (webview):** operator workspace plus one lightweight *output* route per output window, all sharing one renderer package.
3. **Go sidecar:** a compiled binary started and supervised by Tauri on a random free localhost port, protected by a per-launch random bearer token. Owns Bible packages, search index, presentations, themes, history, backups and the sync queue.
4. **SQLite:** a single database file in the OS app-data directory, opened in WAL mode by the sidecar only.
5. **API origin:** production desktop/web clients use `https://biblestage.ekddigital.com/api/v1`; local development may override `VITE_API_BASE_URL`.

**Operator to output flow:** the operator UI sends a *display command* (show item X with theme Y) to the sidecar. The sidecar assigns a monotonically increasing state version and broadcasts the *output state* to every output window over a local WebSocket (or Tauri events as fallback). Output windows are stateless renderers: they receive the full state, so a window that reconnects instantly shows the right content.

### 3.3 Key architecture rules

- **A-01:** Output windows never fetch data from the network or the database directly; they render state pushed by the sidecar.
- **A-02:** Anything the live path needs (passage text, theme, background media) is resolved and cached locally *before* the operator sends it live.
- **A-03:** The sidecar binds to loopback only and rejects requests without the launch token.
- **A-04:** The Rust layer exposes a small, typed command set (list displays, open/close output window, register hotkey, check update). New native features must be added there, not in Go.
- **A-05:** The cloud API is optional. If it is down, the desktop shows a quiet status icon and carries on.
- **A-06:** One shared TypeScript package (`@app/renderer`) draws slides for the operator preview, the audience window, the stage window and, later, OBS browser sources, so they cannot drift apart.
- **A-07:** The desktop SQLite database is local-only and remains independent from the cloud PostgreSQL database; the desktop must not require a cloud connection to present installed content.
- **A-08:** Vue feature code is split by responsibility; Tailwind is the styling workflow, with no feature logic or large component template accumulated in the root app shell.

### 3.4 Repository layout (monorepo)

```
.
├── app/
│   ├── apps/desktop/   # Tauri 2 project (src-tauri/ + Vue app)
│   └── packages/
│       ├── renderer/   # slide renderer, themes, transitions
│       ├── ui/         # design system components
│       ├── api-client/ # generated TS client from OpenAPI
│       └── shared-types/ # common TypeScript types
├── backend/            # Go module (cloud API and sidecar share internal/)
│   ├── cmd/api/        # Vercel Go server
│   ├── internal/website/ # embedded public-site handler and build output
│   └── site/           # Vue/TypeScript/Tailwind public-site package
├── Docs/               # this documentation pack
└── tools/              # package builder, CI scripts
```

### 3.5 Sidecar versus cloud binaries

One Go codebase builds two binaries: `cmd/sidecar` (SQLite, local-only routes, package manager) and `cmd/api` (PostgreSQL, auth, sync, catalogue). The API runs locally on `127.0.0.1:8787` or on Vercel's assigned `PORT`; it reads credentials only from environment variables. The binaries share domain packages through small repository interfaces, with a SQLite and a PostgreSQL implementation each. Sidecars are cross-compiled for windows/amd64, darwin/amd64, darwin/arm64, linux/amd64 and linux/arm64, using pure-Go SQLite (`modernc.org/sqlite`) to avoid CGO and make cross-compilation simple.

The desktop build runs `npm run sidecar:build` to compile the native Go binary into Tauri's resource bundle. At startup, Tauri creates a per-launch token, passes it and the OS configuration directory to the sidecar, reads the sidecar's ephemeral loopback address, and exposes typed IPC commands to Vue. The sidecar is the only process that opens the local registry database.

---

## 04. Database Design

### 4.1 Principles

- UUIDv7 primary keys everywhere so offline-created rows sync without collisions.
- Every syncable table has `created_at`, `updated_at`, `deleted_at` (soft delete), `version` (integer) and `device_id` of last writer.
- Migrations are versioned embedded SQL files under `backend/internal/localdb/migrations/` and run transactionally on start. The sidecar never starts if a migration fails; it preserves the prior database.
- Bible text lives in **per-translation package files**, not in the main database, so installing or removing a Bible never touches user data.
- The main database lives in the OS user configuration directory under `BibleStage/`, uses WAL and foreign keys, and is restricted to the current user where supported.

### 4.2 SQLite (desktop) main database

| Table | Key columns |
| --- | --- |
| `settings` | key, value\_json |
| `translations` | id (internal, for example `kjv`), name, abbreviation, language, provider, provider\_ref, install\_status, package\_path, package\_version, checksum, license\_id |
| `licenses` | id, name, holder, offline\_allowed, redistribution\_allowed, attribution\_text, source\_url, notes |
| `presentations` | id, title, default\_theme\_id, default\_translation\_id, notes |
| `presentation_items` | id, presentation\_id, position, type (`scripture`, `song`, `text`, `media`), payload\_json, theme\_id |
| `songs`, `song_sections` | title, author, copyright, language; section type, label, lyrics, order |
| `themes`, `theme_assets` | id, name, definition\_json, aspect\_ratio; asset id, kind, path, hash |
| `media_assets` | id, kind, path, hash, size, duration |
| `service_programmes`, `service_items` | programme id, title, date; ordered item references |
| `history` | id, shown\_at, translation\_id, reference, output\_id, presentation\_id |
| `display_profiles` | id, machine\_id, output\_role, monitor\_fingerprint, bounds, theme\_id, fail\_safe\_mode |
| `sync_queue` | id, entity, entity\_id, op, payload, attempts, last\_error |
| `backups` | id, created\_at, path, reason |

### 4.3 Bible package file (one SQLite file per translation)

Stored in `<appdata>/bibles/<id>-<version>.biblepkg` (a SQLite database with a fixed schema):

- `meta(key, value)`: id, name, abbreviation, language, version, copyright, license\_id, versification, built\_at, schema\_version.
- `books(book_id, usfm, name, abbreviation, testament, chapter_count, ordinal)`.
- `verses(book_id, chapter, verse, text, text_plain)` with an optional `markup` column for red-letter or footnote spans.
- `verses_fts` (FTS5 virtual table on `text_plain`) built at install time or shipped pre-built.
- `versification_map` for mapping to a canonical scheme.

A signed manifest (`manifest.json`) accompanies the file; see document 07.

### 4.4 PostgreSQL (cloud) schema

| Area | Tables |
| --- | --- |
| Identity | `users`, `sessions`, `devices`, `organizations`, `memberships`, `roles` |
| Catalogue | `bible_providers`, `bible_translations`, `licenses`, `packages`, `package_entitlements` (which user or organisation may download which package) |
| Content sync | `sync_presentations`, `sync_songs`, `sync_themes`, `sync_programmes`, `sync_media`, `sync_events` (append-only change log) |
| Operations | `settings`, `audit_logs`, `download_logs` |

Bible verse text is **not** stored in PostgreSQL unless a licence explicitly allows it. Cloud only holds translation metadata, entitlements and package manifests.

### 4.5 Search index

SQLite FTS5 with a unicode61 tokenizer and diacritic removal, one index per package. Phrase queries, prefix queries, book or testament filters, and ranking by BM25. Reference-style queries (for example `john 3:16`) are parsed first and bypass FTS.

---

## 05. Backend (Go)

### 5.1 Structure

```
backend/
├── cmd/
│   ├── api/            # cloud API (Vercel)
│   └── sidecar/        # desktop local service
├── internal/
│   ├── platform/       # config, logging, http, db, migrate, errors
│   ├── auth/           # sessions, tokens, password and OAuth
│   ├── bible/
│   │   ├── provider/   # BibleProvider interface and registry
│   │   ├── youversion/ # online provider
│   │   ├── esv/        # online provider (no caching)
│   │   ├── publicdomain/ # bible-api.com provider
│   │   ├── local/      # reads installed .biblepkg files
│   │   ├── reference/  # reference parser, USFM and book aliases
│   │   ├── search/     # FTS5 queries
│   │   └── packages/   # download, verify, install, update, remove
│   ├── biblelibrary/   # current local package catalogue, USFM import and reader
│   ├── sidecar/        # current token-protected local HTTP API
│   ├── presentations/
│   ├── songs/
│   ├── themes/
│   ├── media/
│   ├── services/
│   ├── history/
│   ├── display/        # output state hub (WebSocket broadcast)
│   ├── sync/
│   ├── backup/
│   └── licensing/
├── migrations/{sqlite,postgres}/
├── api/openapi.yaml
└── tests/
```

### 5.2 Conventions

- Go 1.27.4 or newer; `chi` router; `slog` structured logging; `context` on every call; errors wrapped with `%w` and mapped to a stable error code set.
- Each domain package exposes a `Service` and a `Repository` interface. Handlers contain no business logic.
- Configuration through environment variables with a typed config struct; secrets never logged.
- OpenAPI is the contract. The TypeScript client is generated from it in CI.
- Table-driven unit tests for every service; integration tests against real SQLite and a PostgreSQL container.

### 5.3 Bible provider interface

```go
type Capabilities struct {
    Passages, Books, Search, Offline, Parallel bool
}

type BibleProvider interface {
    ID() string
    Capabilities(translationID string) Capabilities
    ListTranslations(ctx context.Context, lang string) ([]Translation, error)
    GetBooks(ctx context.Context, translationID string) ([]Book, error)
    GetPassage(ctx context.Context, translationID string, ref Reference) (*Passage, error)
    Search(ctx context.Context, translationID, query string, opts SearchOpts) ([]SearchHit, error)
}
```

Unsupported operations return `ErrNotSupported`. A **Resolver** picks the provider for an internal translation ID in this order: installed local package, then licensed online provider, then public-domain fallback (only for translations that fallback actually carries). `bibleapi:kjv` maps to the KJV public-domain provider and is the default; a separately rights-cleared KJV package can also be installed. The resolver never silently substitutes a different translation.

### 5.4 Sidecar responsibilities

- Serve the local REST API and the output-state WebSocket on loopback with the launch token.
- Manage packages: verify, install, index, remove, report disk use.
- Run migrations, autosave and rolling backups (every 15 minutes while open, keep 20, plus one before every migration and update).
- Maintain the sync queue and flush it when the cloud is reachable.
- Emit a heartbeat so Tauri can restart it if it dies; output windows keep showing the last state during a restart.

**Implemented local Bible scope:** the Go sidecar currently exposes an authenticated package catalogue, installs the eBible.org WEBP and KJV USFM editions, validates the canonical 66-book set, writes SQLite/FTS5 packages and serves installed translations, chapter verse indexes, and local passage text. KJV installation requires territorial confirmation. Other sidecar responsibilities above remain planned.

### 5.5 Cloud API responsibilities

- Authentication and device registration; role-based access.
- YouVersion and ESV proxies so keys stay server-side; rate limiting and request caching **only where terms allow**.
- Catalogue and entitlement checks; issue short-lived signed download URLs for packages.
- Sync endpoints with per-entity version vectors.
- Background jobs: package builds, catalogue refresh, backups, audit exports.

---

## 06. Frontend (Vue 3)

### 6.1 Stack

Vue 3 (Composition API, `<script setup>`), TypeScript strict mode, Vite, Pinia, Vue Router, Tailwind CSS with design tokens as CSS variables, VueUse, `vue-i18n`, Vitest and Playwright. Tailwind utility classes are the default for component styling; global CSS is reserved for resets, tokens and rendering rules that cannot be expressed cleanly as utilities. Headless component primitives (Radix Vue or Reka UI) for accessible dialogs, menus and comboboxes.

### 6.2 Application structure

```
src/
├── app/            # shell, routes, providers
├── features/
│   ├── dashboard/
│   ├── bible/            # reader, reference box, search
│   ├── studio/           # live presentation workspace
│   ├── songs/
│   ├── services/
│   ├── media/
│   ├── themes/
│   ├── bible-library/
│   ├── history/
│   ├── about/         # company information and support links
│   └── settings/
├── outputs/        # routes rendered inside output windows
│   ├── audience.vue
│   └── stage.vue
├── stores/         # Pinia: settings, bible, studio, displays, library
├── services/       # api client, ws client, tauri bridge
└── types/          # shared feature/domain types
```

Keep the root shell small. A feature owns its components and composables; API transport and response types live outside view components. Avoid putting navigation, provider requests, page state and a complete feature template in one file.

### 6.3 State management

- **Server state** (presentations, songs, themes) is fetched through the local API and cached with a small query layer; the sidecar is the source of truth.
- **Live state** (`studio` store) mirrors the sidecar's output state. The UI sends *commands*; it never writes output state locally, so the screen and the operator view cannot disagree.
- **Optimistic UI** only for non-live edits (renaming, reordering).

### 6.4 Shared renderer

`@app/renderer` takes `(slide, theme, outputProfile)` and returns a DOM tree. It handles auto-fit text, line wrapping, reference and copyright lines, backgrounds (including looping video with a poster fallback), and transitions using CSS and the Web Animations API. It must render identically in the operator preview, the audience window and the stage window, and have visual regression tests against golden images per OS.

### 6.5 Tauri bridge

A single typed module wraps the few native commands (`listDisplays`, `openOutput`, `closeOutput`, `registerHotkey`, `getSidecarEndpoint`, `checkForUpdate`). Components never call Tauri APIs directly.

---

## 07. Bible Providers and Packages

### 7.1 Provider catalogue

| Provider | Role | Auth | Offline package? | Notes |
| --- | --- | --- | --- | --- |
| YouVersion Platform API | Primary online source for translations, books, passages, Verse of the Day | `X-YVP-App-Key` header, server-side only | Only where the publisher licence for our app allows storage | Numeric IDs; BSB is `3034`; unlicensed IDs return forbidden; no text search endpoint on the standard key |
| Local packages (`.biblepkg`) | Primary source during live use | None | Yes | Built from licensed or public-domain sources |
| bible-api.com | Supplemental KJV lookup (`bibleapi:kjv`) | None | Online passages only; the separately sourced eBible.org KJV edition can be installed offline | Service lists KJV as "Public Domain"; no published rate limit or uptime guarantee found; avoid bulk requests |
| eBible.org | Current source for offline WEBP and KJV USFM editions | HTTPS download | Yes, for the editions and territories allowed by their terms | Installer checks redirect host, archive bounds, UTF-8, canonical book set and SHA-256; KJV use has a territorial caveat |
| Crossway ESV API | Supplemental ESV passages | `Authorization: Token <key>` | **No** unless Crossway agrees separately | Their terms restrict storage and caching; check current limits |
| Future licensed distributors | NIV, NLT, NKJV, NASB, CSB and others | Per agreement | Per agreement | Entitlement-gated downloads |

You asked for the most flexible design so that any popular translation can be downloaded and used locally. The architecture supports that fully. What decides whether a given translation can be offered is the licence, so the catalogue marks each entry with a status; copyrighted editions require the appropriate publisher entitlement, while public-domain packages are limited to verified allow-listed sources.

### 7.2 Internal translation IDs

Every translation has an internal ID, for example `bibleapi:kjv`, `web`, `bsb`, `niv`, `esv`. The registry maps each to provider references (for example KJV to bible-api.com and BSB to YouVersion `3034`). The UI and database use the internal IDs and do not infer provider access from translation names.

### 7.3 Translation status

| Status | Meaning | UI behaviour |
| --- | --- | --- |
| Installed | A valid local package exists | Usable offline; package update and removal actions are still being built |
| Available | Licence allows download | Download button with size and licence summary |
| Online only | Provider API grants access but storage is not permitted | Usable with internet; badge warns it is not available offline |
| Licence required | No access for this app yet | Shows how to request access; no download path |

### 7.4 Package format

A local `.biblepkg` is currently a SQLite database containing `meta`, `books`, `verses`, and `verses_fts` tables. The installer downloads an eBible.org USFM ZIP over HTTPS, parses it locally and records the source archive's SHA-256 in the package metadata and local registry. It validates archive-size limits and all 66 canonical books before writing the package. This initial format does not yet include a signed manifest or Ed25519 verification; those remain release-hardening work.

The planned signed distribution envelope is:

```json
{
  "id": "kjv",
  "name": "King James Version",
  "abbreviation": "KJV",
  "language": "en",
  "version": "2026.1",
  "schemaVersion": 1,
  "versification": "kjv",
  "license": {
    "id": "public-domain",
    "attribution": "",
    "offlineAllowed": true
  },
  "sha256": "<hash of translation.biblepkg>",
  "sizeBytes": 4800000,
  "signature": "<ed25519 signature of manifest>"
}
```

### 7.5 Package lifecycle

1. **Discover:** the sidecar lists its bundled allow-listed package catalogue; installed packages remain visible offline.
2. **Authorise:** for non-public packages, the cloud API checks the entitlement and issues a short-lived signed URL.
3. **Download:** the current installer downloads over HTTPS into memory with a fixed maximum archive size; resumable downloads and progress events are not yet implemented.
4. **Verify:** the current installer validates the eBible.org redirect host, archive/file bounds, UTF-8, SHA-256, canonical 66-book set and non-empty chapters. Signed manifests, signature verification and explicit schema-version migrations remain planned.
5. **Install:** the current installer writes a temporary local SQLite package, builds the FTS5 index, atomically moves the file into `bibles/`, and registers its licence and checksum in SQLite.
6. **Update (planned):** compare versions; install side by side, switch, then delete the old file.
7. **Remove (planned):** delete the file and index; presentations that reference it show a clear "translation not installed" placeholder rather than failing.

The current package UI supports installation and installed-state display. Download progress, pause/resume, updates, removal and user-file import remain future work.

### 7.6 Importing packages from files

Users can import a `.biblepkg` bundle. It must pass the same verification. Unsigned imports are allowed only for a package type marked user-owned, remain local, are never synced to the cloud, and display a warning that the user is responsible for the licence.

### 7.7 Building packages (tooling)

A `tools/package-builder` CLI converts source formats into `.biblepkg`: USFM or USX (eBible.org), OSIS and Zefania XML, SWORD modules where their licences allow, and publisher-supplied formats under agreement. It validates against the 66-book canon, normalises book IDs to USFM codes, strips markup to plain text for search, and signs the output with the release key.

### 7.8 Licensing registry

A table and an admin screen listing, per translation: copyright holder, licence type, whether offline use, redistribution, display of full chapters and parallel display are allowed, maximum verse limits (if any), required attribution text and placement, permitted regions, and a link to the licence document. Output windows read attribution requirements from this registry and render them automatically.

### 7.9 Reference parsing

A shared parser handles book aliases in multiple languages, roman numerals (`I Cor`, `1 Cor`, `1Co`), ranges (`John 3:16-18`), multiple ranges (`Rom 8:1-4, 28`), whole chapters, and cross-chapter ranges. It outputs canonical USFM references (for example `JHN.3.16-18`). Parsing is tested against a corpus of at least 2,000 real-world abbreviations.

The current offline reader accepts canonical USFM book codes with a chapter, optional single verse/range, or whole chapter. The multilingual alias, multiple-range and cross-chapter parser and its large corpus remain planned.

### 7.10 Caching rules for online providers

Caching is allowed only when the provider terms allow it. YouVersion data may be cached on the server for the periods the licence permits (the earlier project used 30 days for translation lists and 7 days for passages as a starting point; confirm against current terms). ESV is not cached on disk. Cache rules are stored per provider in configuration, not hardcoded.

---

## 08. Presentation Engine and Multi-Monitor

### 8.1 Concepts

- **Slide:** a renderable unit (scripture block, song section, text, media) with content and an optional theme override.
- **Output:** a named destination (audience, stage, future OBS) with its own profile (resolution, aspect ratio, theme, fail-safe mode).
- **Output state:** `{version, outputId, slide, theme, visibility (shown | hidden), frozen, transition}`. Pushed by the sidecar.
- **Preview state:** the next candidate slide, rendered in the operator UI only.

### 8.2 Operator controls

| Action | Behaviour |
| --- | --- |
| Send to live (Enter) | Preview slide becomes Live using the configured transition |
| Hide (blank) | Output shows background only (or black), keeping the item ready |
| Freeze | Output keeps the current frame; operator can navigate and prepare freely; unfreeze applies the pending live selection |
| Next / Previous | Moves within the item (verse groups) then to the next item in the programme |
| Quick reference | Focus the reference box from anywhere |

The Live indicator is always visible, with a coloured frame and text such as `LIVE` or `FROZEN` or `HIDDEN`.

### 8.3 Auto-splitting passages

A passage is split into slides by the renderer according to the theme (font size, margins, aspect ratio) so no slide overflows. Modes: by verse, by N verses, by maximum lines, or fit-to-screen. Splitting never breaks mid-verse unless a single verse exceeds a screen. The operator can override with manual break markers.

### 8.4 Display management

The Tauri layer enumerates monitors (position, size, scale factor, name) and emits events when displays change. The sidecar stores a **monitor fingerprint** (position, size, scale, name) in `display_profiles` so profiles survive reboots even when OS indexes change.

**Output window creation:** borderless, always-on-top optional, fullscreen on the target monitor, cursor hidden, no taskbar entry where the OS allows, transparent background mode for overlays. Windows load the `/outputs/audience` route and connect to the local WebSocket.

**Hot-plug behaviour:**

1. Monitor removed: output window closes or moves according to *fail-safe mode* (hold last frame on remaining screen is **never** the default, to avoid projecting onto the operator display; the default is to close the window and show a warning toast).
2. Monitor returns: if auto-reopen is on, the window reopens on it and receives the current state; otherwise a one-click prompt appears.

### 8.5 Cross-platform caveats to design for

- **macOS:** fullscreen spaces and the menu bar; use simple fullscreen windows rather than native Spaces; Screen Recording and Accessibility permissions for global hotkeys.
- **Windows:** per-monitor DPI scaling; avoid exclusive fullscreen.
- **Linux:** X11 versus Wayland differences (global hotkeys and window placement are limited on Wayland; document the fallback and prefer in-app shortcuts there); GPU video decoding varies, so keep a poster-frame fallback for video backgrounds.
- **Webview differences:** WebView2 (Windows), WKWebView (macOS), WebKitGTK (Linux) differ in video codec support. Standardise on H.264 MP4 and VP9 WebM and transcode on import if needed.

### 8.6 Transitions

Cut, cross-fade, slide, and background-persistent fade (the background stays while text changes). Duration 0 to 2000 ms. Transitions run in the renderer only; the sidecar sends the target state and the transition spec.

### 8.7 Stage monitor (P1)

Shows current slide, next slide, clock, elapsed and countdown timers, and operator notes. Own theme and layout. Content comes from the same output state plus the programme list.

### 8.8 Output integrations (P1 and P2)

- **OBS browser source (P1):** the sidecar serves the output route over HTTP on loopback (token optional) so OBS can load `http://127.0.0.1:<port>/outputs/overlay`, with transparent background.
- **NDI (P2):** separate optional native component, kept out of the core so licensing and size are isolated.
- **Data file output (P2):** write current reference and text to files for external tools.

### 8.9 BibleShow feature parity checklist

| BibleShow feature | Our equivalent | Status |
| --- | --- | --- |
| Version and passage selection | FR-BIB-01 to 04 | MVP |
| Preview and display | FR-PRS-01 | MVP |
| Multiple versions | FR-BIB-05, FR-PRS-05 | MVP |
| Text browsing | FR-BIB-01 | MVP |
| Themes, backgrounds | FR-THM-01 to 03 | MVP |
| Display windows | FR-DSP-01 to 05 | MVP |
| NDI | Section 8.8 | P2 |
| Data file output and still capture | FR-DSP-08, FR-PRS-12 | P1/P2 |
| Program list file operations | FR-SVC-03 | P1 |
| Session and persistent verse history | FR-PRS-09 | MVP/P1 |
| AutoPlay playlist and timing controls | FR-PRS-08 | P1 |
| Keyboard shortcuts | FR-KEY-01, 02 | MVP |
| Bible module management | FR-LIB-01 to 10 | MVP |
| Freeze | FR-PRS-02 | MVP |
| Browser context controls | FR-BIB-10 | P1 |
| Reader and slide text scaling | FR-BIB-12 | MVP |
| Theme gallery filtering and unsaved-change warning | FR-THM-05 | P1 |
| Bundled art, licensed local photo backgrounds, and CSS gradients | FR-THM-06 to 10 | MVP/P1 |
| Local panel preferences and language selection | FR-PREF-01 | P1 |

Reference screenshots are a behavior/design guide, not a requirement to copy the legacy visual design. BibleShow reference screenshots remain excluded from Git; their derived feature requirements are captured in this document. The separately approved background photographs are bundled as optimized local app assets with descriptive names and retained source credits.

---

## 09. UI/UX Design System

### 9.1 Design goals

Modern, calm and fast. It should feel closer to a professional creative tool than to a legacy utility. The operator must be able to work in a dim room under pressure, so clarity beats decoration.

Bundled themes must work offline. Original SVG art, CSS gradients, and owner-supplied Unsplash photographs are packaged as local assets; no background image is fetched from an API or remote URL at presentation time. The owner confirmed the photographs were downloaded as free images. Keep their photographer, source photo ID, source page, and licence URL in the background registry, use descriptive local filenames, and retain credits in the picker. Resize photographic assets for 16:9 slides and apply a dark overlay so scripture remains legible. Openverse research identified potential public-domain/CC0 candidates, including [Dark ocean background](https://openverse.org/image/ed762a13-c29b-450b-8ff0-968011ec112a), [Night Mountains](https://openverse.org/image/36feec9f-ff72-48a2-b072-326c3c0bc7f7) and [Spruce close up](https://openverse.org/image/919bf6bb-b9c9-4698-8c01-823bc00e95c1). They are not bundled: indexed licence metadata is not a substitute for checking the original source and attribution requirements.

The reference background folder contained 21 unique image files by SHA-256. Keep all 21 local source images under descriptive filenames without the `Unsplash` suffix; the app ships optimized WebP copies and records each photographer, source photo ID, and source filename. User-provided photographs featuring printed Bible text or people remain available in the photo category only when their contrast and composition remain suitable for scripture overlays.

### 9.2 Principles

1. **Live is sacred:** Live state is always visible and visually distinct (coloured frame, badge, different surface tone).
2. **Keyboard first:** every frequent action has a shortcut and a visible hint.
3. **No modal surprises during live use:** dialogs never block Next/Previous or Hide.
4. **Progressive disclosure:** simple by default, advanced options behind clear panels.
5. **Dark by default, light available:** both themes designed, not inverted.
6. **Predictable layout:** panels can be resized and saved as layouts, but the default works without any setup.

### 9.3 Design tokens

Colour, type and spacing are defined once as tokens (CSS variables) and every screen uses tokens, never raw hex values. The palette is warm and low-glare: golds and maroon on deep brown or cream, so text is always high contrast and comfortable in a dim sanctuary or a bright office.

#### Brand palette (source colours)

| Name | Hex | Role in the product |
| --- | --- | --- |
| Primary dark brown | `#1F1C18` | Dark theme base; text colour on gold fills |
| Gold | `#C8A061` | Brand accent: fills, icons, borders, logo |
| Light gold | `#D4AF6A` | Accent text, hover and highlights on dark backgrounds |
| Maroon | `#8E0E00` | Live state, emphasis, destructive actions (light theme) |
| Deep navy | `#182E5F` | Preview state, information, links on light backgrounds |
| Light background | `#FDF9F2` | Light theme base; text colour on dark |
| Charcoal text | `#1A1A1A` | Body text on light backgrounds |

#### Colour rules (these keep text clean and readable)

1. **Gold is a fill, not a text colour, on light backgrounds.** Gold `#C8A061` on cream is only 2.3:1. On light surfaces use dark gold `#7A5C22` for accent text and links (5.9:1).
2. **Text on gold is always dark brown `#1F1C18`** (7.0:1 on gold, 8.2:1 on light gold). Never white or cream on gold.
3. **Text on maroon and navy is cream `#FDF9F2`** (9.0:1 and 12.6:1).
4. **Body text is at least 7:1; secondary text at least 4.5:1.** Muted text is never used for anything the operator must read during a service.
5. **Colour never carries meaning alone.** Live, Frozen, Hidden, errors and success always add a text label and an icon.
6. **Maroon is not used as text on dark backgrounds** (too dark). Dark theme uses a brighter coral red for Live.
7. **Blend by tint, not by new hues.** Hover, pressed and selected states are the same colour mixed with the surface (gold at 12%, 18%, 24% opacity). No extra colours outside this table.
8. **One accent per view.** Gold marks the primary action; red marks Live; blue marks Preview. Everything else stays neutral brown or cream.

#### Dark theme tokens (default)

| Token | Hex | Use | Contrast |
| --- | --- | --- | --- |
| `bg-base` | `#1F1C18` | App background | n/a |
| `surface` | `#2A2620` | Panels, cards | n/a |
| `surface-raised` | `#36312A` | Menus, dialogs, hovered rows | n/a |
| `border` | `#4A4338` | Dividers (decorative) | n/a |
| `border-strong` | `#8C7B5E` | Input and button outlines, focus ring base | 3:1 or more on base |
| `text-primary` | `#FDF9F2` | Headings, body | 16.2 base, 14.3 surface, 12.3 raised |
| `text-secondary` | `#CFC6B6` | Labels, captions | 10.0 base, 8.9 surface, 7.6 raised |
| `text-muted` | `#A39A8A` | Hints, placeholders, timestamps | 6.1 base, 5.4 surface, 4.6 raised |
| `accent-text` | `#D4AF6A` | Links, active nav, section labels | 8.2 base, 7.3 surface, 6.2 raised |
| `accent-fill` | `#C8A061` | Primary buttons (text `#1F1C18`) | 7.0 |
| `live` | `#FF6B57` | LIVE badge text and frame | 6.0 base, 5.4 surface |
| `preview` | `#7FA3E8` | PREVIEW badge text and frame | 6.7 base, 6.0 surface |
| `success` | `#6FCB8E` | Installed, saved | 8.6 base |
| `warning` | `#E8B04A` | Online only, licence notice | 8.7 base |
| `danger` | `#FF8A7A` | Errors, delete | 6.6 surface |

#### Light theme tokens

| Token | Hex | Use | Contrast |
| --- | --- | --- | --- |
| `bg-base` | `#FDF9F2` | App background | n/a |
| `surface` | `#FFFFFF` | Panels, cards, inputs | n/a |
| `surface-sunken` | `#F5EEE0` | Sidebars, table headers | n/a |
| `border` | `#E5DAC4` | Dividers (decorative) | n/a |
| `border-strong` | `#8C7B5E` | Input and button outlines, focus ring base | 3.9 on cream, 4.1 on white |
| `text-primary` | `#1A1A1A` | Headings, body | 16.6 cream, 17.4 white, 15.1 sunken |
| `text-secondary` | `#4A443B` | Labels, captions | 9.2 cream, 8.3 sunken |
| `text-muted` | `#6B6355` | Hints, placeholders | 5.7 cream, 5.9 white, 5.1 sunken |
| `accent-text` | `#7A5C22` | Links, active nav | 5.9 cream, 6.2 white, 5.4 sunken |
| `accent-fill` | `#C8A061` | Primary buttons (text `#1F1C18`) | 7.0 |
| `live` | `#8E0E00` | LIVE badge text and frame | 9.0 cream, 9.5 white |
| `preview` | `#182E5F` | PREVIEW badge text and frame | 12.6 cream, 13.2 white |
| `success` | `#1E6B3A` | Installed, saved | 6.2 cream |
| `warning` | `#8A5A00` | Online only, licence notice | 5.7 cream |
| `danger` | `#B3261E` | Errors, delete | 6.2 cream |

Contrast values are WCAG ratios calculated from the hex values. Re-run the check in CI whenever a token changes (a small script that fails the build if any text pair drops below its minimum).

#### Component colour mapping

| Component | Dark theme | Light theme |
| --- | --- | --- |
| Primary button | Gold fill, brown text | Gold fill, brown text |
| Secondary button | Transparent, `border-strong`, cream text | Transparent, `border-strong`, charcoal text |
| Destructive button | Coral outline and text, filled on confirm | Maroon fill, cream text |
| Sidebar | `bg-base` with gold left bar on the active item | `surface-sunken` with gold left bar |
| LIVE badge and output frame | Coral `#FF6B57` frame, 3 px, with the word LIVE | Maroon frame, 3 px, with the word LIVE |
| PREVIEW badge and frame | Blue `#7FA3E8` frame | Navy frame |
| FROZEN | Amber `#E8B04A` with a pause icon | Dark amber `#8A5A00` with a pause icon |
| HIDDEN | Muted text with an eye-off icon | Muted text with an eye-off icon |
| Focus ring | 2 px light gold `#D4AF6A`, 2 px offset | 2 px navy `#182E5F`, 2 px offset |
| Selection highlight | Gold at 24% on surface | Gold at 30% on cream |
| Translation status chips | Installed green, Available gold, Online only amber, Licence required muted | Same, using light theme tokens |

#### Output (projector) colours

Output themes are separate from the operator UI. Defaults guarantee readable scripture: cream `#FDF9F2` text on dark brown `#1F1C18` (16.2:1) with a soft shadow, or charcoal `#1A1A1A` on cream (16.6:1). The theme editor warns when a chosen text and background pair falls below 7:1 and when text sits over an image or video without a darkening overlay.

#### Typography and spacing

UI font Inter; scripture font a readable serif option (for example Source Serif); tabular figures for timers. Sizes 12, 13, 14, 16, 20, 24 and 32 px. Spacing on a 4 px scale. Radius 6, 10 and 16 px. Motion 120 ms for hover, 200 ms for panels and 300 ms for overlays, reduced when the system asks for less motion.

#### CSS token snippet

```css
:root {
  --brown: #1F1C18; --gold: #C8A061; --gold-light: #D4AF6A;
  --maroon: #8E0E00; --navy: #182E5F; --cream: #FDF9F2; --charcoal: #1A1A1A;
}
:root[data-theme="dark"] {
  --bg: #1F1C18; --surface: #2A2620; --surface-raised: #36312A;
  --text: #FDF9F2; --text-2: #CFC6B6; --text-muted: #A39A8A;
  --accent-text: #D4AF6A; --accent-fill: #C8A061; --on-accent: #1F1C18;
  --live: #FF6B57; --preview: #7FA3E8; --success: #6FCB8E;
  --warning: #E8B04A; --danger: #FF8A7A; --border-strong: #8C7B5E;
}
:root[data-theme="light"] {
  --bg: #FDF9F2; --surface: #FFFFFF; --surface-sunken: #F5EEE0;
  --text: #1A1A1A; --text-2: #4A443B; --text-muted: #6B6355;
  --accent-text: #7A5C22; --accent-fill: #C8A061; --on-accent: #1F1C18;
  --live: #8E0E00; --preview: #182E5F; --success: #1E6B3A;
  --warning: #8A5A00; --danger: #B3261E; --border-strong: #8C7B5E;
}
```

#### Logo usage

The high-resolution `BibleStage-Logo.png` is the artwork source for the website, desktop sidebar, and scripture preview. The desktop public copy is resized to 512 pixels on its longest edge, preserving the original aspect ratio while reducing installer size. The desktop UI uses that PNG as its browser favicon; Tauri's multi-size native icons are packaged separately. Keep the artwork's aspect ratio and clear space, and do not recolour or stretch it.

### 9.4 Navigation

Left sidebar: Dashboard, Bible, Studio, Songs, Services, Media, Themes, Bible Library, History, About, Settings. It stays sticky while workspace content scrolls and can scroll independently on short displays. A global command palette (`Ctrl/Cmd+K`) jumps to any screen, song, passage or action.

### 9.5 Studio screen (most important)

```
+--------------------------------------------------------------+
| Top bar: service name | outputs status | LIVE badge | clock    |
+--------------+-----------------------------+-----------------+
| Programme    |  PREVIEW (next)             |  LIVE (current) |
| list         |  rendered slide             |  mirrors output |
| (drag to     +-----------------------------+-----------------+
| reorder)     | Reference box [ jn 3:16-18 ] [translation chips]  |
|              | Slide strip: thumbnails of split slides           |
+--------------+---------------------------------------------------+
| Hide  Freeze  Prev  Next  Send Live   Theme: <picker>  Trans: <picker> |
+--------------------------------------------------------------+
```

- Reference box accepts typed references with inline autocomplete and shows a verse preview as you type.
- Translation chips toggle parallel display and show installed or online-only status.
- Slide strip shows overflow-safe thumbnails; clicking selects into Preview, double-click sends Live.

### 9.6 Other screens

| Screen | Key elements |
| --- | --- |
| Dashboard | Next service, recent presentations, quick reference entry, display status, update and licence alerts |
| About | EKD Digital mission and website, verified support contacts, license terms, and contact path for sponsorship or patronage; no in-app payment processing |
| Bible | Book/chapter/verse browser, reader with parallel columns, search with highlights, send-to-preview button on each verse |
| Bible Library | Tabs: Installed, Available, Online only; cards with abbreviation, language, size, licence badge, download progress |
| Themes | Gallery plus editor with live sample slide, background picker, typography panel, shadow/outline controls, aspect ratio switcher |
| Songs | List and editor with section blocks (verse, chorus, bridge), arrangement ordering, lyric slide preview |
| Services | Timeline of items, templates, run mode |
| Media | Grid of images and videos, folder tree, import with transcoding status |
| History | Searchable table, one-click re-send to preview |
| Settings | General, Displays, Shortcuts, Backups, Account, Providers (key status only, never keys) and licences |
| Displays setup wizard | Shows each monitor with a numbered identify overlay, assign role, test pattern, save profile |
| Public website | Product overview, platform downloads, release notes, legal pages, and verified support details; shares the production domain without replacing API routes |

The About view uses EKD Digital's public About and Contact pages as its source of truth: `support@ekddigital.com`, WhatsApp `+86 18506832159`, and phone `+231 889233833`. Sponsorship and patronage enquiries link to support; the app does not collect payments or publish an unverified donation destination.

### 9.7 Accessibility

Full keyboard traversal, visible focus rings, semantic landmarks, screen-reader labels on icon buttons, minimum 4.5:1 text contrast in the operator UI, text scaling to 150%, colour is never the only indicator (Live also uses text and icon).

### 9.8 Output design defaults

Built-in output themes use the brand palette: Classic Dark (cream on brown, gold reference line), Clean Light (charcoal on cream), Royal Navy (cream on navy), Maroon Heritage (cream on maroon with gold accents), Lower Third (transparent, light text with shadow), High Contrast (white on black), plus a few with looping video backgrounds under a darkening overlay. Themes ship as JSON plus assets and are portable between operating systems.

---

## 10. API Reference (draft)

Cloud routes are versioned under `/api/v1`; the local sidecar uses `/v1`. Both return JSON. The cloud OpenAPI file in `backend/api/openapi.yaml` is the public API contract.

### 10.1 Sidecar (local, per-launch bearer token)

The Go sidecar binds to `127.0.0.1` on an ephemeral port. Tauri launches it with a random per-run token; every request, including health checks, includes `Authorization: Bearer <token>`. These endpoints are local IPC and are not part of the production cloud API.

| Method and path | Purpose |
| --- | --- |
| `GET /v1/healthz` | Sidecar startup probe |
| `GET /v1/bible/packages` | List locally available package definitions and installation status |
| `POST /v1/bible/packages/{id}/install` | Install a package; body may include `userConfirmedTerritorialRights` |
| `GET /v1/bible/installed` | List installed local translations |
| `GET /v1/bible/{translationID}/chapters/{bookCode}/{chapter}/verses` | Return verse numbers from an installed package |
| `GET /v1/bible/{translationID}/passages/{USFM}` | Read an installed passage without network access |

The following sidecar endpoints are planned and are not yet implemented:

| Method and path | Purpose |
| --- | --- |
| `GET /bible/translations` | Installed and catalogue translations with status |
| `GET /bible/books?translation=kjv` | Books of a translation |
| `GET /bible/passage?translation=kjv&ref=JHN.3.16-18` | Passage text (parallel: repeat `translation`) |
| `GET /bible/parse?q=jn 3:16` | Parse typed reference to canonical form |
| `GET /bible/search?q=love&translation=kjv&book=JHN` | Local full-text search |
| `GET /library/packages` | Package catalogue with entitlements |
| `POST /library/packages/{id}/install` | Start download and install (returns job ID) |
| `GET /library/jobs/{id}` and `/events` | Progress (JSON and server-sent events) |
| `DELETE /library/packages/{id}` | Remove package |
| `POST /library/import` | Import from file path |
| `CRUD /presentations`, `/songs`, `/themes`, `/services`, `/media` | Content management |
| `GET /history`, `DELETE /history/{id}` | History |
| `POST /output/command` | `show`, `hide`, `freeze`, `unfreeze`, `next`, `prev`, `goto` |
| `GET /output/state` | Current output state |
| `WS /output/stream` | State broadcast to output windows |
| `GET/PUT /settings` | Settings |
| `POST /backup`, `POST /backup/restore` | Backups |
| `POST /sync/run` | Trigger sync |

### 10.2 Cloud API

| Method and path | Purpose |
| --- | --- |
| `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | Authentication |
| `GET /devices`, `POST /devices`, `DELETE /devices/{id}` | Device registry |
| `GET /bible/catalogue` | Translation catalogue with status per account |
| `GET /api/v1/bible/translations?language=en` | YouVersion translations plus supplemental public-domain KJV |
| `GET /api/v1/bible/chapters/{book}/{chapter}/verses?translationId=` | Chapter-specific verse index for online translations |
| `GET /api/v1/bible/passages/{reference}?translationId=` | Passage via provider; omitted translation ID defaults to `bibleapi:kjv`; credentials stay server-side |
| `GET /bible/packages` | Downloadable packages the account is entitled to |
| `POST /bible/packages/{id}/download-url` | Short-lived signed URL |
| `POST /sync/pull`, `POST /sync/push` | Change-log sync with cursor |
| `CRUD /organizations`, `/memberships` | Organisation management (P1) |
| `GET /licenses` | Licensing registry |

Note: Bible full-text search is **not** a cloud endpoint, because the provider does not expose it; search runs locally on installed packages.

### 10.4 Public website routes

| Route | Purpose |
| --- | --- |
| `/` | Public BibleStage product landing page |
| `/downloads` | Verified desktop releases and, later, separately rights-checked Bible packages |
| `/docs` | Getting started, current operating guide, screenshot gallery, shortcut status, and platform notes |
| `/terms` | Terms of Use; legal review required before launch |
| `/privacy` | Privacy Policy describing actual product and website data practices |
| `/support` | Verified EKD Digital support and contact options |

The initial pages are implemented in `backend/site` and served by the existing Go service at `https://biblestage.ekddigital.com`. `backend/build.sh` builds the Tailwind-styled Vue bundle into `internal/website/dist` before compiling the Go binary, which embeds those assets. The Vercel project root remains `backend`; no second project or Services routing is required. The API handler retains `/api/v1/*`, and unknown API paths must not fall through to the website's single-page-app route. The pages are not live until the updated build is deployed. The legal pages are drafts and require review before launch.

The public guide must document the current app accurately. Use real app screenshots, focused crops, and callouts only where they clarify a step; keep captions concise and distinguish implemented features from planned ones. BibleShow informs workflow requirements only; its manual text, images, and interface design are not copied.

The YouVersion Platform API documentation instructs developers to accept the license agreements for the Bible versions they use and provides per-edition license metadata. Check the exact agreement and permitted-use scope before implementing local downloads or redistribution; the BibleStage software license does not grant rights to the Bible text. See [YouVersion API Usage](https://developers.youversion.com/api-usage) and [YouVersion Licenses API](https://developers.youversion.com/api/licenses).

The target desktop platforms are Windows, macOS and mainstream Linux distributions. Exact minimum operating-system and hardware requirements must be published with the first verified installer rather than guessed before release.

### 10.3 Standards

Pagination by cursor; ISO 8601 UTC timestamps; idempotency keys on write endpoints used by sync; rate limits returned in headers; 401 versus 403 used consistently (403 also for licence-forbidden translations, with `code: "license_forbidden"`).

---

## 11. Security, Licensing, Offline and Sync

### 11.1 Credentials and secrets

- YouVersion and ESV keys exist **only** on the cloud server (environment or secret store). The desktop app calls the cloud proxy; it never holds provider keys.
- User refresh tokens are stored in the OS keychain (Windows Credential Manager, macOS Keychain, Secret Service on Linux), never in plain files.
- The sidecar listens on loopback with a per-launch random token and rejects other origins.

### 11.2 Transport and access

HTTPS with modern TLS for all cloud calls; certificate pinning optional for P2. Short-lived access tokens, rotating refresh tokens, role-based access (owner, admin, operator, viewer), rate limiting, input validation on every route, and audit logs for sign-ins, package downloads, role changes and exports.

### 11.3 Package and update integrity

Ed25519-signed manifests, SHA-256 checks, signed application updates (Tauri updater), and reproducible release builds. The public updater key is embedded in the app; the private key is backed up outside the repository and stored as a GitHub Actions secret. Never commit or log private signing material.

### 11.4 Licensing compliance

- Licensing registry (document 07) is mandatory for every translation.
- Download endpoints enforce entitlements server-side; the client UI is not trusted.
- Attribution text is rendered automatically where required.
- Export features (print, data files) respect redistribution limits.
- Takedown path: the catalogue can mark a package revoked; clients stop offering it and, where the licence demands, remove it on next sync.

### 11.5 Offline behaviour

| Situation | Behaviour |
| --- | --- |
| No internet at launch | App starts normally; online-only translations are greyed with an offline badge |
| Internet drops mid-service | No visible interruption; background tasks pause quietly |
| Cloud down | Same as offline |
| First run with no internet | Bundled starter package (public-domain translation) so the app is useful immediately |

The installer bundles at least one public-domain translation (for example WEB or KJV) so a brand-new offline install can present scripture.

### 11.6 Synchronisation design

- Local-first: every change is written to SQLite and appended to `sync_queue`.
- **Push/pull with cursors:** the cloud keeps an append-only `sync_events` log; devices pull events after their cursor and push queued ones.
- **Conflicts:** per-entity `version` and `updated_at`; non-overlapping field changes merge; overlapping edits keep both versions (the loser becomes a duplicate titled with the device name) rather than silently discarding.
- **Deletes** are soft deletes propagated as tombstones for 90 days.
- **Large files** (media, themes) transfer through resumable uploads with content hashes for deduplication.
- Licensed Bible text never rides the sync channel unless the licence allows; only metadata does.

### 11.7 Privacy

Collect the minimum: account email, device name, content the user chooses to sync, and optional crash reports (opt-in). No scripture-usage analytics tied to a person without consent. Provide account deletion and data export.

### 11.8 Project source-code licensing

Project-owned source and documentation are covered by the repository's custom `LICENSE`: free use, modification, and free redistribution are allowed, including use within a business; selling the software, bundling it as a paid product, or charging for access is prohibited. This is source-available, not OSI-approved open source. Obtain qualified legal review before public release. Bible text, fonts, backgrounds, dependencies, and other third-party assets retain their own separate licences and must be checked independently.

---

## 12. Testing, Deployment and Roadmap

### 12.1 Testing strategy

| Layer | Tooling | Focus |
| --- | --- | --- |
| Go unit | `testing` | Provider routing, KJV mapping, USFM parsing, package SQLite/FTS5, local chapter/passage reads, sidecar token and route contracts |
| Go integration | SQLite, PostgreSQL via testcontainers | Migrations, repositories, API |
| Contract | OpenAPI validation | Clients and server stay in sync |
| Frontend unit | Vitest | Stores, adaptive slide typography and renderer layout maths |
| Component and visual | Playwright, golden screenshots per OS | Renderer parity across Windows, macOS, Linux |
| End to end | Playwright against the built app | Open reference, send live, freeze, hide, theme apply |
| Multi-monitor | Manual checklist plus virtual displays in CI where possible | Hot-plug, fail-safe, DPI |
| Soak | Scripted 2-hour run advancing slides every few seconds | Memory growth, dropped frames |
| Offline | Network blocked at firewall | NFR-01 and NFR-06 |
| Security | `govulncheck`, dependency audit, secret scanning | Key leaks, package tampering |

A manual **pre-service test plan** (10 minutes) ships with every release: launch, check displays/HDMI projection, send a passage live, freeze, hide, switch translation, verify long and bilingual slide readability, kill the network.

### 12.2 CI/CD

- GitHub Actions matrix: windows-latest, macos-latest (x64 and arm64), ubuntu-latest.
- Steps: lint, test, build sidecar per target, build Tauri bundle, sign (Windows Authenticode, macOS Developer ID plus notarisation), upload artifacts, publish updater manifest.
- Linux outputs: AppImage and `.deb` first, `.rpm` later.
- Backend and public website: connect the GitHub repository to Vercel with the project root set to `backend` and the Go Framework Preset. The `sh ./build.sh` command installs and builds the Vue/TypeScript/Tailwind package and compiles the Go server with the site embedded. Vercel's Go runtime is currently Beta; the server listens on Vercel's `PORT`. Configure `DATABASE_URL` to point to PostgreSQL on the existing VPS and set `YOUVERSION_API_KEY` as an encrypted Vercel environment variable (never commit it). No Vercel database is used. Confirm VPS firewall/TLS connectivity, deploy, then verify all public pages and `/api/v1/health` on `https://biblestage.ekddigital.com`.

### 12.3 Environments

Development (local), staging (Vercel preview with staging database/key), production (Vercel with the production domain/database/key). A separate YouVersion app key per environment.

### 12.4 Roadmap and build order (agent-friendly)

Each step produces something runnable and is small enough for one agent session. Reference requirement IDs in every task.

**Current Bible-library baseline:** the Go sidecar package catalogue, WEBP/KJV USFM import, local SQLite/FTS5 storage, chapter verse indexes, and offline passage reads are implemented and covered by Go tests. The desktop build compiles and bundles the sidecar. Progress reporting/resume, signed manifests, package updates/removal/import, broader licensed catalogue integration, and production deployment of the online chapter-index API remain outstanding.

| Phase | Deliverable | Key requirements |
| --- | --- | --- |
| 0 | Monorepo, CI matrix, modular Tauri + Vue app with strict TypeScript and Tailwind styling | A-01 to A-08 |
| 1 | Sidecar foundations: config, SQLite, migrations, settings, token auth, backups | FR-BAK-01, A-07 |
| 2 | Reference parser and book data; `.biblepkg` reader; starter package; local passage API | FR-BIB-01 to 04 |
| 3 | FTS5 search and search UI | FR-BIB-06, 07 |
| 4 | Bible Library: catalogue, download, verify, install, remove, import | FR-LIB-01 to 10 |
| 5 | Renderer package and Studio UI: preview, live, hide, freeze, shortcuts | FR-PRS-01 to 06, FR-KEY |
| 6 | Display management and output windows with hot-plug handling | FR-DSP-01 to 05 |
| 7 | Theme studio with bundled backgrounds, gallery filters, unsaved-change protection, import and export | FR-THM-01 to 03, 05, 06 |
| 8 | Presentations, program lists, session/persistent history and file operations | FR-PRS-07, 09, FR-SVC |
| 9 | **MVP hardening:** soak test, accessibility pass, signing, installers | Acceptance criteria 2.8 |
| 10 | Cloud API, accounts, YouVersion proxy, catalogue and entitlements, Vercel web admin | FR-SYN, doc 10.2 |
| 11 | Sync | FR-SYN-01 to 03 |
| 12 | Songs, stage monitor, AutoPlay playlists/timing, announcements and operator preferences | FR-SNG, FR-DSP-06, FR-PRS-08, 11, FR-PREF-01 |
| 13 | OBS browser source and remote control; NDI and XML/PNG data-file output as P2 | Section 8.8 |
| 14 | Public product website at `/`, `/downloads`, `/terms`, `/privacy`, and `/support`; publish only verified release artifacts and rights-cleared Bible packages | FR-WEB-01 to 05 |

### 12.5 Risks

| Risk | Mitigation |
| --- | --- |
| Copyrighted translations unavailable offline | Launch with public-domain library; pursue publisher agreements in parallel; keep online-only path |
| Wayland and macOS limits on global hotkeys | In-app shortcuts as baseline; documented permission steps |
| Webview video differences | Standard codecs, import-time transcoding, poster fallback |
| Sidecar crash during service | Heartbeat restart; outputs keep last frame; autosave |
| Provider API changes or key revoked | Provider abstraction, cached catalogue, local packages unaffected |
| Scope creep | Strict MVP list in document 02; later phases gated on MVP acceptance |

### 12.6 Prompt template for coding agents

> You are implementing **\<task>** for the BibleStage project. Read the project documentation pack, especially sections **\<doc numbers>**. Satisfy requirement IDs **\<IDs>**. Do not change architecture rules A-01 to A-06. Write tests first for new Go services. Keep Rust code limited to the typed command set in section 6.5. Report what you changed and which acceptance checks now pass.
