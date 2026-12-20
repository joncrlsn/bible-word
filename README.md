Web interface and Go API for Bible word-study prompts powered by the Parallel AI Responses API. Replicates `~/play/bible-word/bible-word.sh` in a single binary + container, deployable to Google Cloud Run.

## Local development

1. Create `.parallel-api-key` containing your Parallel API key
   (get one at https://platform.parallel.ai), or set `PARALLEL_API_KEY`.
2. `make run` (or `go run .`) — serves on http://localhost:8080

## Docker

- `make docker-build` / `make docker-push` — build and push to GAR
- `make docker-run` — run locally with `.parallel-api-key` mounted

## Deploy to Cloud Run

Requires a Secret Manager secret named `parallel-api-key` containing the API key:

```
echo -n "your-key" | gcloud secrets create parallel-api-key --data-file=-
make deploy
```

The deploy step mounts it via `--update-secrets=PARALLEL_API_KEY=parallel-api-key:latest`.

## API

- `GET /api/v1/templates` — list prompt templates
- `POST /api/v1/ask` — `{template, ref, word, effort, translation, raw}` → `{answer, citations}`
- `GET /api/v1/health` — health check
