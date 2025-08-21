CURRENT_DIR := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
BRANCH := $(shell git rev-parse --abbrev-ref HEAD)
SHORT_HASH := $(shell git rev-parse --short=8 HEAD)
IMAGE_VERSION := $(BRANCH)-$(SHORT_HASH)

.PHONY: lint
lint:
	golangci-lint run --timeout=10m

.PHONY: helm-clean
helm-clean:
	rm -rf $(CURRENT_DIR)/deploy/test

.PHONY: helm-gen
helm-gen:
	rm -rf $(CURRENT_DIR)/deploy/helm_generated
	cp -r $(CURRENT_DIR)/deploy/helm $(CURRENT_DIR)/deploy/helm_generated
	sed -i.bak -e "s|{{APP_VERSION}}|$(IMAGE_VERSION)|g" $(CURRENT_DIR)/deploy/helm_generated/*/values.yaml
	sed -i.bak -e "s|{{REGISTRY_GROUP}}|$(REGISTRY_GROUP)|g" $(CURRENT_DIR)/deploy/helm_generated/*/values.yaml
	sed -i.bak -e "s|{{APP_VERSION}}|$(IMAGE_VERSION)|g" $(CURRENT_DIR)/deploy/helm_generated/*/Chart.yaml
	sed -i.bak -e "s|{{BUILD_VERSION}}|$(HELM_BUILD)|g" $(CURRENT_DIR)/deploy/helm_generated/*/Chart.yaml
	sed -i.bak -e "s|{{COMMON_CHART}}|$(COMMON_CHART_REPO)|g" $(CURRENT_DIR)/deploy/helm_generated/*/Chart.yaml