CONTROLLER_GEN ?= $(shell go env GOPATH)/bin/controller-gen

.PHONY: generate
## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
generate:
	$(CONTROLLER_GEN) object paths="./api/..."

.PHONY: manifests
## Generate CustomResourceDefinition (CRD) YAML manifests into config/crd/bases.
manifests:
	$(CONTROLLER_GEN) crd paths="./api/..." output:crd:artifacts:config=config/crd/bases

.PHONY: install
## Install CRDs into the K8s cluster specified in ~/.kube/config.
install: manifests
	kubectl apply -f config/crd/bases

.PHONY: uninstall
## Uninstall CRDs from the K8s cluster specified in ~/.kube/config.
uninstall:
	kubectl delete -f config/crd/bases --ignore-not-found

.PHONY: run
## Run a controller from your host against the cluster.
run: manifests generate
	go run ./cmd/main.go


