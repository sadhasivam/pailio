# Pail-IO

## Minio S3 Testing

export AWS_ACCESS_KEY_ID=pailiodev
export AWS_SECRET_ACCESS_KEY=pailiodev
export AWS_REGION=us-east-1

go run examples/s3-local/main.go

## Azurite Azure Testing

export AZURE_STORAGE_CONNECTION_STRING="DefaultEndpointsProtocol=http;AccountName=devstoreaccount1;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;BlobEndpoint=http://127.0.0.1:10000/devstoreaccount1;"

### GCP Testing

1. Create Service Account
   a. Login to GCP Admin console
   b. Search for Service Account
   c. Create new Service Account and click continue
   d. Add Roles: Storage Object User, Storage Object Creator, Storage Insights Collector Service
   e. Continue & Done
2. In the Created Service Account click ... icon and click Manage Keys
   a. Create Keys

export GOOGLE_APPLICATION_CREDENTIALS=pailio-a4e2ffa6d407.json

### Commands

go run cmd/pailio/main.go ls --driver gcs --dsn gcs://pail-io

go run cmd/pailio/main.go put \
 --driver gcs \
 --dsn gcs://pail-io \
 --key demo/pail-io-drop.txt \
 --file ./pail-io-drop.txt

go run cmd/pailio/main.go get \
 --driver gcs \
 --dsn gcs://pail-io \
 --key demo/pail-io-drop.txt

go run cmd/pailio/main.go rm \
 --driver gcs \
 --dsn gcs://pail-io \
 --key demo/pail-io-drop.txt
