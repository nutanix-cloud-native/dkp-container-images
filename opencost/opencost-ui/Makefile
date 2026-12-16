SOURCE_IMAGE_REPO ?= ghcr.io/opencost/opencost-ui
SOURCE_IMAGE_VERSION ?= 1.119.2
SOURCE_IMAGE ?= $(SOURCE_IMAGE_REPO):$(SOURCE_IMAGE_VERSION)

LIBEXPAT_VERSION ?= 2.11.0-r0

REPO ?= $(shell gh repo view --json name --template '{{.name}}')
ORG ?= $(shell gh repo view --json owner --template '{{.owner.login}}')

TARGET_IMAGE_REPO ?= ghcr.io/${ORG}/${REPO}/opencost/opencost-ui
TARGET_IMAGE_VERSION ?= $(SOURCE_IMAGE_VERSION)-ntnx.1
TARGET_IMAGE ?= $(TARGET_IMAGE_REPO):$(TARGET_IMAGE_VERSION)

.PHONY: docker-build
docker-build:
	docker build --build-arg="SOURCE_IMAGE=$(SOURCE_IMAGE)" --build-arg="LIBEXPAT_VERSION=$(LIBEXPAT_VERSION)" -t $(TARGET_IMAGE) .

.PHONY: build-args
build-args:
	@echo "SOURCE_IMAGE=$(SOURCE_IMAGE)"
	@echo "LIBEXPAT_VERSION=$(LIBEXPAT_VERSION)"
	@echo "TARGET_IMAGE=$(TARGET_IMAGE)"
	@echo "TARGET_IMAGE_VERSION=$(TARGET_IMAGE_VERSION)"
