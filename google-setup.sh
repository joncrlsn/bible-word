#PROJECT_ID="bible-word-$(tr -dc 'a-z0-9' </dev/urandom | head -c4)"
#gcloud projects create "$PROJECT_ID" --name="Bible Word"
#gcloud config set project "$PROJECT_ID"
#echo "Created project: $PROJECT_ID"


PROJECT_ID=bible-word-h656
REGION=us-central1
BILLING_ACCT_ID=011207-6E39F0-5B98F3


# Link billing (required for Cloud Run, Secret Manager, Artifact Registry)
gcloud billing projects link "$PROJECT_ID" \
  --billing-account="$BILLING_ACCT_ID"

read -p "Hit Enter: " x

# Enable required APIs
gcloud services enable run.googleapis.com secretmanager.googleapis.com artifactregistry.googleapis.com \
  --project=$PROJECT_ID

read -p "Enabled APIs.  Hit Enter: " x

# Create the GAR repo that Makefile pushes to
gcloud artifacts repositories create docker \
  --repository-format=docker \
  --location=$REGION \
  --project=$PROJECT_ID

read -p "Created docker repo.  Hit Enter: " x

# Create the runtime service account
gcloud iam service-accounts create bible-word \
  --display-name="Bible Word" \
  --project=$PROJECT_ID

read -p "Created SA. Hit Enter: " x

# Store the Parallel API key in Secret Manager
gcloud secrets create parallel-api-key \
     --data-file=.parallel-api-key \
     --project=$PROJECT_ID \
     --replication-policy=automatic

read -p "Created secret.  Hit Enter: " x

# Let the service account read that one secret
gcloud secrets add-iam-policy-binding parallel-api-key \
  --member="serviceAccount:bible-word@$PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor" \
  --project=$PROJECT_ID

read -p "Gave SA ability to read the secret.  Hit Enter: " x

