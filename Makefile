GOOGLE_PROJECT_ID = bible-word-h656
REGION = us-central1
GAR_IMAGE = $(REGION)-docker.pkg.dev/$(GOOGLE_PROJECT_ID)/docker/bible-word:latest

run:
	@go run .

build:
	@go build -o server .

docker-build:
	echo "GAR_IMAGE=$(GAR_IMAGE)"
	@docker buildx build --platform linux/amd64 -t $(GAR_IMAGE) .

#docker-push: docker-build
docker-push:
	echo "GAR_IMAGE=$(GAR_IMAGE)"
	@docker push $(GAR_IMAGE)

docker-run:
	docker run --rm -p 8080:8080 -v $(PWD)/.parallel-api-key:/app/.parallel-api-key $(GAR_IMAGE)

deploy:
	@gcloud run deploy bible-word \
	  --image=$(GAR_IMAGE) \
	  --service-account=bible-word@$(GOOGLE_PROJECT_ID).iam.gserviceaccount.com \
	  --region=$(REGION) \
	  --platform=managed \
	  --allow-unauthenticated \
	  --update-secrets=PARALLEL_API_KEY=parallel-api-key:latest \
	  --port=8080 \
	  --max-instances=10 \
	  --cpu=.5 \
	  --memory=128Mi
