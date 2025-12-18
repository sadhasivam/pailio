.PHONY: \
  gcs-ls gcs-put gcs-get gcs-rm \
  minio-ls minio-put minio-get minio-rm \
  localstack-ls localstack-put localstack-get localstack-rm \
  azurite-ls azurite-put azurite-get azurite-rm

PAILIO := go run cmd/pailio/main.go
BUCKET := pail-io
KEY    := demo/pail-io-drop.txt
FILE   := ./pail-io-drop.txt

AZURITE_STORAGE_ACCOUNT := devstoreaccount1
AZURITE_STORAGE_KEY := "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="
AZURITE_STORAGE_CONNECTION_STRING := "DefaultEndpointsProtocol=http;AccountName=devstoreaccount1;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;BlobEndpoint=http://127.0.0.1:10000/devstoreaccount1;"

# =========================================================
# GCS (Native)
# =========================================================

gcs-ls:
	GOOGLE_APPLICATION_CREDENTIALS=$(GOOGLE_APPLICATION_CREDENTIALS) \
	$(PAILIO) ls \
	  --driver gcs \
	  --dsn gcs://$(BUCKET)

gcs-put:
	GOOGLE_APPLICATION_CREDENTIALS=$(GOOGLE_APPLICATION_CREDENTIALS) \
	$(PAILIO) put \
	  --driver gcs \
	  --dsn gcs://$(BUCKET) \
	  --key $(KEY) \
	  --file $(FILE)

gcs-get:
	GOOGLE_APPLICATION_CREDENTIALS=$(GOOGLE_APPLICATION_CREDENTIALS) \
	$(PAILIO) get \
	  --driver gcs \
	  --dsn gcs://$(BUCKET) \
	  --key $(KEY)

gcs-rm:
	GOOGLE_APPLICATION_CREDENTIALS=$(GOOGLE_APPLICATION_CREDENTIALS) \
	$(PAILIO) rm \
	  --driver gcs \
	  --dsn gcs://$(BUCKET) \
	  --key $(KEY)

# =========================================================
# MinIO (S3 compatible)
# =========================================================

minio-ls:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) ls \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:9000&region=us-east-1&pathStyle=true"

minio-put:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) put \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:9000&region=us-east-1&pathStyle=true" \
	  --key $(KEY) \
	  --file $(FILE)

minio-get:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) get \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:9000&region=us-east-1&pathStyle=true" \
	  --key $(KEY)

minio-rm:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) rm \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:9000&region=us-east-1&pathStyle=true" \
	  --key $(KEY)

# =========================================================
# LocalStack (S3)
# =========================================================

localstack-ls:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) ls \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:4566&region=us-east-1&pathStyle=true"

localstack-put:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) put \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:4566&region=us-east-1&pathStyle=true" \
	  --key $(KEY) \
	  --file $(FILE)

localstack-get:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) get \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:4566&region=us-east-1&pathStyle=true" \
	  --key $(KEY)

localstack-rm:
	AWS_ACCESS_KEY_ID=pailiodev \
	AWS_SECRET_ACCESS_KEY=pailiodev \
	AWS_REGION=us-east-1 \
	$(PAILIO) rm \
	  --driver s3 \
	  --dsn "s3://$(BUCKET)?endpoint=http://localhost:4566&region=us-east-1&pathStyle=true" \
	  --key $(KEY)

# =========================================================
# Azurite (Azure Blob)
# =========================================================

azurite-ls:
	AZURE_STORAGE_ACCOUNT=$(AZURITE_STORAGE_ACCOUNT) \
	AZURE_STORAGE_KEY=$(AZURE_STORAGE_KEY) \
	AZURE_STORAGE_CONNECTION_STRING=$(AZURITE_STORAGE_CONNECTION_STRING) \
	$(PAILIO) ls \
	  --driver azure \
	  --dsn "azure://$(AZURITE_STORAGE_ACCOUNT)/$(BUCKET)?endpoint=http://localhost:10000/devstoreaccount1"

azurite-put:
	AZURE_STORAGE_ACCOUNT=$(AZURITE_STORAGE_ACCOUNT) \
	AZURE_STORAGE_KEY=$(AZURE_STORAGE_KEY) \
	AZURE_STORAGE_CONNECTION_STRING=$(AZURITE_STORAGE_CONNECTION_STRING) \
	$(PAILIO) put \
	  --driver azure \
	  --dsn "azure://devstoreaccount1/$(BUCKET)?endpoint=http://localhost:10000/devstoreaccount1" \
	  --key $(KEY) \
	  --file $(FILE)

azurite-get:
	AZURE_STORAGE_ACCOUNT=$(AZURITE_STORAGE_ACCOUNT) \
	AZURE_STORAGE_KEY=$(AZURE_STORAGE_KEY) \
	AZURE_STORAGE_CONNECTION_STRING=$(AZURITE_STORAGE_CONNECTION_STRING) \
	$(PAILIO) get \
	  --driver azure \
	  --dsn "azure://devstoreaccount1/$(BUCKET)?endpoint=http://localhost:10000/devstoreaccount1" \
	  --key $(KEY)

azurite-rm:
	AZURE_STORAGE_ACCOUNT=$(AZURITE_STORAGE_ACCOUNT) \
	AZURE_STORAGE_KEY=$(AZURE_STORAGE_KEY) \
	AZURE_STORAGE_CONNECTION_STRING=$(AZURITE_STORAGE_CONNECTION_STRING) \
	$(PAILIO) rm \
	  --driver azure \
	  --dsn "azure://devstoreaccount1/$(BUCKET)?endpoint=http://localhost:10000/devstoreaccount1" \
	  --key $(KEY)
