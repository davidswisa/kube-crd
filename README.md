# HelloApp Kubernetes CRD & Controller in Go

A minimal, from-scratch Kubernetes Custom Resource Definition (CRD) and Controller built in Go using `apimachinery`, `controller-runtime`, and `controller-gen`.

---

## Architecture Overview

This project defines a custom Kubernetes resource **`HelloApp`** (`helloapps.demo.example.com`).
When a user applies a `HelloApp` resource specifying `spec.message` and `spec.count`, the Go controller watches for changes, renders the repeated greeting, and updates `status.renderedGreeting` and `status.ready`.

```mermaid
flowchart LR
    A[Go Structs\napi/v1alpha1] -->|make manifests| B[CRD YAML\nconfig/crd/bases]
    B -->|make install| C[(Kubernetes API)]
    D[Sample CR\nconfig/samples] -->|kubectl apply| C
    C <-->|Watch & Reconcile| E[Go Controller\nmake run]
```

---

## Project Structure

```text
.
├── api/v1alpha1/
│   ├── helloapp_types.go          # CRD Go types (Spec, Status, validation & printer markers)
│   ├── groupversion_info.go       # Registers HelloApp & HelloAppList into K8s Scheme
│   └── zz_generated.deepcopy.go   # Auto-generated DeepCopyObject methods (via controller-gen)
├── cmd/
│   └── main.go                    # Controller Manager entrypoint
├── config/
│   ├── crd/bases/
│   │   └── demo.example.com_helloapps.yaml  # Auto-generated OpenAPI v3 CRD manifest
│   └── samples/
│       └── helloapp_sample.yaml   # Sample HelloApp Custom Resource (CR)
├── internal/controller/
│   └── helloapp_controller.go     # Reconcile loop watching HelloApp resources
├── Makefile                       # Helper targets for codegen, CRD install, and running
└── go.mod
```

---

## Prerequisites

- **Go** (1.22+)
- **`kubectl`** connected to a running Kubernetes cluster (`kubectl cluster-info`)
- **`controller-gen`** CLI:
  ```bash
  go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest
  ```

---

## How It Works (Step-by-Step)

1. **API Types (`api/v1alpha1/helloapp_types.go`)**:
   - `HelloAppSpec` defines desired inputs (`message` and `count` with `1..10` OpenAPI validation).
   - `HelloAppStatus` defines observed state (`renderedGreeting` and `ready`).
   - `+kubebuilder:*` comment markers configure status subresources, schema validation, and custom `kubectl get` columns.
2. **Scheme & DeepCopy (`api/v1alpha1/groupversion_info.go` & `zz_generated.deepcopy.go`)**:
   - Maps Go structs to GroupVersionKind `demo.example.com/v1alpha1, Kind=HelloApp`.
   - `make generate` generates `DeepCopyObject()` methods required by `runtime.Object`.
3. **CRD Manifest (`config/crd/bases/demo.example.com_helloapps.yaml`)**:
   - `make manifests` inspects Go structs/markers and generates the Kubernetes `CustomResourceDefinition` YAML.
4. **Reconciler (`internal/controller/helloapp_controller.go`)**:
   - Watches `HelloApp` events, computes the greeting string, checks idempotency, and updates `/status` via `r.Status().Update()`.

---

## Quickstart: Run & Verify

### 1. Generate DeepCopy Code & CRD Manifests
Whenever you modify `api/v1alpha1/helloapp_types.go`, regenerate code and YAML:
```bash
make generate
make manifests
```

### 2. Install the CRD into Kubernetes
Register the `HelloApp` resource type in your cluster:
```bash
make install
```
Verify the CRD exists:
```bash
kubectl get crd helloapps.demo.example.com
```

### 3. Apply a Sample Custom Resource (Before Starting Controller)
```bash
kubectl apply -f config/samples/helloapp_sample.yaml
kubectl get helloapps
```
Expected output (`READY` is blank because the controller isn't running yet):
```text
NAME             MESSAGE              COUNT   READY
my-first-hello   Hello from Go CRD!   3
```

### 4. Start the Go Controller
In a terminal, run the controller locally against your cluster:
```bash
make run
```
*(Leave this running, or open a second terminal for the verification steps below.)*

### 5. Verify Reconciliation & Status Updates
Check the custom resource table (custom printer columns):
```bash
kubectl get helloapps
```
Expected output:
```text
NAME             MESSAGE              COUNT   READY
my-first-hello   Hello from Go CRD!   3       true
```

Inspect the full `status` subresource written by the Go controller:
```bash
kubectl get helloapp my-first-hello -o yaml
```
Look at the `status` section at the bottom:
```yaml
spec:
  count: 3
  message: Hello from Go CRD!
status:
  ready: true
  renderedGreeting: Hello from Go CRD! | Hello from Go CRD! | Hello from Go CRD!
```

### 6. Verify OpenAPI Schema Validation
Try patching `spec.count` to `99` (exceeding `// +kubebuilder:validation:Maximum=10`):
```bash
kubectl patch helloapp my-first-hello --type='merge' -p '{"spec":{"count":99}}'
```
Expected rejection from the Kubernetes API server:
```text
The HelloApp "my-first-hello" is invalid: spec.count: Invalid value: 99: spec.count in body should be less than or equal to 10
```

Try a valid update (`count: 2`) and check the updated greeting:
```bash
kubectl patch helloapp my-first-hello --type='merge' -p '{"spec":{"count":2}}'
kubectl get helloapp my-first-hello -o jsonpath='{.status.renderedGreeting}{"\n"}'
```

---

## Cleanup

Delete the sample resource and uninstall the CRD from the cluster:
```bash
kubectl delete -f config/samples/helloapp_sample.yaml --ignore-not-found
make uninstall
```
