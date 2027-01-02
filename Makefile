ARTIFACT_REGISTRY_REGION = us-central1
CLOUD_RUN_REGION = us-central1
ARTIFACT_REPOSITORY_URL_BASE = $(ARTIFACT_REGISTRY_REGION)-docker.pkg.dev/$(PROJECT)/$(REPO)

COMMIT_HASH := $(shell git rev-parse --verify --short HEAD)
BUILD_TIME := $(shell date +"%Y-%m-%dT%H:%M:%S%:z")
LINKER_VARS := -X 'main.gitRevision=$(COMMIT_HASH)' -X 'main.buildTime=$(BUILD_TIME)'

BUILD := go build -ldflags="$(LINKER_VARS)"
BUILD_ARMV6 := GOOS=linux GOARCH=arm GOARM=6 go build -ldflags="-s -w $(LINKER_VARS)"
BUILD_ARMV7 := GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w $(LINKER_VARS)"

OUT_DIR := out

MAKEFILE_DIR := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))

all: iotcorelogger lambda readtemp api apiclient devicectl

.PHONY: iotcorelogger
iotcorelogger: proto
	$(BUILD) -o $(OUT_DIR)/$@ ./cmd/$@
	$(BUILD_ARMV7) -o $(OUT_DIR)/armv7/$@ ./cmd/$@
	$(BUILD_ARMV6) -o $(OUT_DIR)/armv6/$@ ./cmd/$@

.PHONY: readtemp
readtemp:
	$(BUILD) -o $(OUT_DIR)/$@ ./cmd/$@
	$(BUILD_ARMV7) -o $(OUT_DIR)/armv7/$@ ./cmd/$@
	$(BUILD_ARMV6) -o $(OUT_DIR)/armv6/$@ ./cmd/$@

.PHONY: api
api:
	$(BUILD) -o $(OUT_DIR)/$@ ./cmd/$@

.PHONY: lambda
lambda:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o $(OUT_DIR)/bootstrap ./cmd/$@
	cd $(OUT_DIR) && zip $@.zip bootstrap

.PHONY: apiclient
apiclient:
	$(BUILD) -o $(OUT_DIR)/$@ ./cmd/$@

.PHONY: devicectl
devicectl:
	$(BUILD) -o $(OUT_DIR)/$@ ./cmd/$@

api-image: check-env
	docker build -f MeasurementService.Dockerfile -t $(ARTIFACT_REPOSITORY_URL_BASE)/api .

api-image-remote: check-env
	gcloud --project=$(PROJECT) builds submit \
	  --region=$(ARTIFACT_REGISTRY_REGION) \
	  --config cloudbuild-api.yaml \
	  --substitutions=TAG_NAME="$(ARTIFACT_REPOSITORY_URL_BASE)/api"

web-image: check-env
	docker build -f Web.Dockerfile -t $(ARTIFACT_REPOSITORY_URL_BASE)/web .

web-image-remote: check-env
	gcloud --project=$(PROJECT) builds submit \
	  --region=$(ARTIFACT_REGISTRY_REGION) \
	  --config cloudbuild-web.yaml \
	  --substitutions=TAG_NAME="$(ARTIFACT_REPOSITORY_URL_BASE)/web"

run-web: check-env
	docker run -p 8080:8080 -e DEBUG_GQL_PLAYGROUND="true" -v $(MAKEFILE_DIR)/keys:/keys:ro -v ~/.aws:/root/.aws:ro --env-file .env $(ARTIFACT_REPOSITORY_URL_BASE)/web

deploy-web: check-env
	gcloud --project=$(PROJECT) run deploy $(SERVICE) --region=$(CLOUD_RUN_REGION) --image=$(ARTIFACT_REPOSITORY_URL_BASE)/web

.PHONY: proto
proto:
	# Get protoc from https://github.com/protocolbuffers/protobuf/releases
	# Install the Go and Go gRPC plugins like this:
	#   go install google.golang.org/protobuf/cmd/protoc-gen-go
	#   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc
	protoc --include_imports --include_source_info \
	  --descriptor_set_out=measurementpb/measurement.pb.descriptor \
	  --go_out=module=github.com/mtraver/environmental-sensor:. \
	  --go-grpc_out=module=github.com/mtraver/environmental-sensor:. \
	  measurement.proto

gqlgen:
	go run github.com/99designs/gqlgen generate --verbose
	cd client && npm run codegen

.PHONY: awscerts
awscerts:
	> awscerts/amazon_root_certs.pem; \
	for url in \
		"https://www.amazontrust.com/repository/AmazonRootCA1.pem" \
		"https://www.amazontrust.com/repository/AmazonRootCA3.pem" \
	; do \
		echo "# $$url" >> awscerts/amazon_root_certs.pem; \
		wget -O - "$$url" >> awscerts/amazon_root_certs.pem; \
	done

check-env:
ifndef PROJECT
	$(error PROJECT is undefined)
endif
ifndef REPO
	$(error REPO is undefined)
endif
ifndef SERVICE
	$(error SERVICE is undefined)
endif

clean:
	rm -rf $(OUT_DIR)
