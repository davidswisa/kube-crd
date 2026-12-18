CONTROLLER_GEN ?= $(shell go env GOPATH)/bin/controller-gen

.PHONY: generate
## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
generate:
	$(CONTROLLER_GEN) object paths="./api/..."

.PHONY: manifests
## Generate CustomResourceDefinition (CRD) YAML manifests into config/crd/bases.
manifests:
	$(CONTROLLER_GEN) crd paths="./api/..." output:crd:artifacts:config=config/crd/bases

