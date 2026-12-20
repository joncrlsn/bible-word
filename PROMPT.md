# Bible Word — Dockerized Web App

## Goal

Build a Docker container that provides both a web interface and a Go backend
process. The web + Go process together replicate what `~/play/bible-word/bible-word.sh`
does on the command line.

## Architecture

- **Web interface** — prompts the user to enter the information needed
  (prompt template, scripture reference, word, reasoning effort, Bible
  translation).
- **Go API process** — when the web form's submit button is pressed, the web UI
  calls the Go API. The Go process:
  1. Loads the chosen prompt template from a set of templates
     (`~/play/bible-word/prompts`, i.e. `english.txt`, `greek-nt.txt`,
     `greek-ot.txt`, `hebrew-ot.txt`).
  2. Substitutes `{{REF}}`, `{{WORD}}`, and `{{TRANS}}` placeholders with the
     user's input (collapsing whitespace/newlines).
  3. Submits the resulting prompt to the configured AI — the Parallel
     Responses API at `https://api.parallel.ai/v1/responses`
     (`model: "parallel"`, with a `reasoning.effort` of
     low/medium/high).
  4. Returns the response to the web interface, which displays the answer
     text and its source citations.

## Reference behavior (from `~/play/bible-word/bible-word.sh`)

- Script usage: `./bible-word.sh <template> "<ref>" "<word>" [--effort low|medium|high] [--translation KJV|WEB|...] [--raw]`
- `--list` lists available templates.
- Templates: `english`, `greek-nt`, `greek-ot`, `hebrew-ot`.
- Requires `PARALLEL_API_KEY` (env var or `.env` file); error if missing.
- API request body: `{"model": "parallel", "input": "<prompt>", "reasoning": {"effort": "<effort>"}}`
- Response parsing: extract `output[].content[]` where
  `type == "output_text"`, collect `url_citation` annotations, print answer
  text followed by a "Sources:" list of unique citation titles/URLs.
- Answer formatting: insert a newline before numbered list items
  (`\d{1,2}\.\s`).
- `--raw` prints the full JSON response.

## Reference implementation

`~/work/declarations` is the model app. Key patterns to follow:

- **Single Go binary serves everything**: `main.go` registers `/` (UI) and
  `/api/...` routes, listens on `:8080`. UI is a Go `html/template` string in
  `ui.go` with Tailwind CSS via CDN (`cdn.tailwindcss.com`) and vanilla JS —
  no build step, no node, no separate web server. The user likes this approach;
  follow it unless there is a clearly better suggestion.
- **Secret handling pattern** (from `api.go` `getESVToken`):
  - In Cloud Run, the API key arrives as an **environment variable** populated
    from Google Secret Manager via `gcloud run deploy --update-secrets`
    (see `Makefile`: `--update-secrets=ESV_API_TOKEN=esv-api-token:latest`).
    The Go code just reads `os.Getenv`.
  - Locally, it falls back to a **file** in the working directory
    (`.esv-api-token`), checked via `os.Stat`/`os.ReadFile`.
  - A startup validation (`validateESVToken`) exits with a clear error if the
    key isn't available.
- **Cloud Run detection**: `isCloudRun()` checks `K_SERVICE` env var — use the
  same helper to decide env-var-vs-file behavior and other cloud-only logic.
- **Dockerfile**: two-stage golang:1.24-alpine build → alpine:3.20 runtime,
  `CGO_ENABLED=0`, exposes 8080.
- **Makefile**: `docker-build` pushes to GAR
  (`$(REGION)-docker.pkg.dev/$(GOOGLE_PROJECT_ID)/docker/<name>:latest`),
  `deploy` runs `gcloud run deploy` with `--update-secrets` and `--port=8080`.

## API key requirements

- The Parallel API key must be stored in a **Google Secret Manager secret**
  for Cloud Run (mounted as env var via `--update-secrets` in the deploy
  step, e.g. `PARALLEL_API_KEY=parallel-api-key:latest`).
- When run **locally**, the app must default to reading the key from a
  **local filesystem file** (e.g. `.parallel-api-key`, mirroring
  `.esv-api-token`). Env var should still take precedence if set.
- The key must never be baked into the image or committed to the repo.

## As-built structure

- `main.go` — routes, server, Cloud Run detection, key resolution
- `api.go` — Parallel Responses API client (build prompt, POST, parse answer
  + citations, markdown rendering)
- `prompts.go` — embed templates via `go:embed` (`//go:embed prompts/*.txt`),
  substitute `{{REF}}`/`{{WORD}}`/`{{TRANS}}`, collapse whitespace, template
  ordering/labels. **Embed only** — no filesystem reads at runtime.
- `references.go` — Bible book → testament lookup and template/reference
  validation
- `ui.go` — html/template UI (Tailwind CDN + vanilla JS)
- `prompts/` — templates with dash-separated (`- `) questions instead of
  numbered items
- `api_test.go`, `prompts_test.go`, `references_test.go` — unit tests
- `Dockerfile`, `Makefile`, `README.md`
- Go deps: `goldmark` (markdown→HTML) + `bluemonday` (HTML sanitization)

## API endpoints (as built)

- `GET /api/v1/templates` — returns `[{name, label}]` in display order
- `POST /api/v1/ask` — body `{template, ref, word, effort, translation, raw}`;
  returns `{prompt, answer, answer_html, citations}` (raw mode returns
  `{prompt, raw}`)
- `POST /api/v1/prompt` — same fields minus effort/raw; returns `{prompt}`
  (formatting instruction stripped) without calling the AI. Used by the
  "Ask Google" button.
- `GET /api/v1/health` — health check

## Usage limits

- `/api/v1/ask` is capped at **100 weighted units per UTC day across all
  users** (in-memory counter; returns 429 when exhausted). Effort levels
  are weighted by approximate Parallel pricing: **low = 1, medium = 5,
  high = 15** — so the cap allows ~100 low-effort asks, ~20 medium, or
  ~6 high per day. Only validated requests consume quota. `/api/v1/prompt`
  is exempt — it never calls Parallel, so Ask Google is unlimited.
- The counter is per-process, so it is only a true global limit because
  Cloud Run runs **`--max-instances=1`**. Brief overlap can occur during
  a deploy (old + new revisions), and restarts reset the count.
- Rationale: the site is public (`--allow-unauthenticated`); without a
  cap anyone could burn Parallel API credit. One instance also keeps
  cost near zero — asks are I/O-bound on Parallel's 15–60s latency, so
  a single instance handles far more than the daily cap requires.

## UI/UX decisions

- The form field is labeled **"Prompt Template"** (not "Template"); the
  dropdown shows short friendly names — Greek NT, Hebrew OT, Greek OT (LXX),
  English — while submitting the internal template name (`greek-nt`, etc.).
  All prompt templates phrase the goal as what the verse says **"to"** the
  believer (not "about").
- **Display order is fixed**: Greek NT, Hebrew OT, Greek OT (LXX), English
  (English last).
- The translation field is labeled **"English Translation"**.
- **Reasoning effort and "Raw JSON response" are hidden by default**; they
  only appear when the URL contains `?debug` (e.g. `/?debug`). Default effort
  is `low`.
- Two submit buttons sit side by side: **"Ask Parallel"** (calls
  `/api/v1/ask`) and **"Ask Google"** (calls `/api/v1/prompt`, then opens
  `https://www.google.com/search?udm=50&q=<url-encoded prompt>` in a new
  tab — `udm=50` selects Google's AI Mode; no Parallel formatting
  instruction, no API cost). The tab is opened synchronously on click to
  avoid popup blockers, then navigated once the prompt is built.
- The **exact prompt sent to the AI** is returned by the API and shown in a
  collapsible "Prompt sent to AI" section (collapsed by default); the display
  puts each `- ` prompt item on its own line. The appended formatting
  instruction is stripped from the displayed prompt (it is still sent to
  Parallel).
- An **"About these prompts"** collapsible section lives inside the form card
  (below the fields, above the Ask button) explaining what the prompts ask
  and expanding lexicon names (BDAG, LEH, HALOT, BDB, Strong's, Thayer's).
- **Reference/template validation**: the server identifies the Bible book and
  testament in the reference and rejects mismatches (e.g. `hebrew-ot` with a
  New Testament book) with a 400 suggesting the right prompt. `english`
  accepts any *recognized* book; **unrecognized book names are always
  rejected** (e.g. `jonathan`). Book list includes abbreviations and
  Apocrypha/LXX books (Tobit, Maccabees, etc.).
- **Prompt templates use `- ` dash items** instead of `1.` numbering, name
  lexicons by full title at first mention (BDAG, LEH, HALOT, BDB, Strong's,
  Thayer's, OED), and a formatting instruction is appended to every built
  prompt asking for markdown with bold key terms and blank-line-separated
  sections.
- **Post-processing guarantees section spacing**: `[n]` citation markers are
  stripped, line-start numbered items (`1.`/`1)`) are rewritten to `- `
  bullets (inline prose like "verse 1." is untouched), and a blank line is
  forced before each top-level `- `/`* ` item.
- **Citation markers can't be linked inline**: Parallel's `url_citation`
  annotations all span the entire response (`start_index:0, end_index:len`),
  and the `[n]` numbers in the text are Parallel's internal retrieval
  numbering — not mappable to the exposed sources. Markers are stripped; the
  deduplicated annotation URLs are shown as the Sources list.
- **Markdown is rendered server-side** (goldmark) and sanitized (bluemonday
  UGC policy) into `answer_html`; the UI injects it with `innerHTML` and has
  custom CSS for paragraphs, lists, bold, links, code, blockquotes, headings.
- **Page header** is compact and left-aligned: title "Bible Word Study" with
  the subtitle "Research any word in any Bible verse — English, Hebrew, or
  Greek." on the same baseline; browser tab title matches.
- **Form state persists** in `localStorage` on submit (Ask click), so a page
  refresh keeps template, reference, word, and translation — including the
  template, which would otherwise reset to the first dropdown option.
- **Print behavior**: a print-only one-line summary reads like a sentence —
  `Word study of "loved" in John 3:16 (KJV) — Greek NT prompt.` — and
  `@media print` rules hide the header, form card, prompt/raw details, and
  sources. The hiding only applies after a query (`body.has-result`), so
  printing before the first Ask still shows the normal page. The form fields
  are not labeled in print (no "Prompt:"/"Reference:" prefixes needed since
  the sentence already conveys it).

## Notes

- The Parallel call can take 15–60s; the UI shows a spinner and the HTTP
  client timeout is 180s (Cloud Run's default 300s request timeout is fine).
- `PARALLEL_API_KEY` comes from Secret Manager on Cloud Run / `.parallel-api-key`
  locally (see API key requirements above).
