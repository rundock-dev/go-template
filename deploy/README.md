# deploy/

How to deploy the service. The Kubernetes manifests under
[`kubernetes/`](kubernetes/) are a **starting point** — read them, adjust names,
image references, replica counts, and resource sizing to your platform before
applying.

## 1. Build and publish the image

The service is a single static binary (`./cmd/api`, `CGO_ENABLED=0`). Build and
push an image to your registry:

```sh
make docker-build              # build the image locally
docker tag go-template:latest REGISTRY/go-template:1.0.0
docker push REGISTRY/go-template:1.0.0
```

Then set that reference in [`kubernetes/deployment.yaml`](kubernetes/deployment.yaml)
(the `image:` field, which ships as a `REGISTRY/go-template:latest` placeholder).

## 2. Configuration and secrets

The container reads all configuration from the environment — only
`internal/config` reads it, and a real environment variable always wins (see
[`docs/CONFIGURATION.md`](../docs/CONFIGURATION.md)). The manifests split config
into two objects and mount both with `envFrom`:

| Object | Holds | Example |
|--------|-------|---------|
| ConfigMap | Non-secret config: `APP_ENV`, `HTTP_*`, `LOG_*`, `METRICS_*`, and non-secret `DB_*`/`REDIS_*` tuning | [`kubernetes/configmap.example.yaml`](kubernetes/configmap.example.yaml) |
| Secret | Secret config: `DB_DSN`, `REDIS_PASSWORD` | [`kubernetes/secret.example.yaml`](kubernetes/secret.example.yaml) |

Copy the `*.example.yaml` files, drop the `.example`, and fill in real values —
but do **not** commit real secrets. In production, generate the Secret from a real
secret manager (External Secrets Operator, HashiCorp Vault, Sealed Secrets, or a
cloud provider CSI driver) rather than applying a committed file.

## 3. Health and readiness probes

The service exposes three plaintext health endpoints on the HTTP port (`8080`):

| Endpoint | Meaning | Used by |
|----------|---------|---------|
| `/livez` | Process is up and the event loop is responsive. | Liveness probe — restart on failure. |
| `/readyz` | Dependencies (database, Redis) are reachable; safe to receive traffic. | Readiness probe — remove from the Service on failure. |
| `/healthz` | Aggregate health detail (for humans/dashboards). | Manual checks, uptime monitoring. |

The Deployment wires a **liveness** probe to `GET /livez` and a **readiness**
probe to `GET /readyz`. Keep these mapped correctly: a failing `/readyz` should
drain traffic without killing the pod, while a failing `/livez` triggers a
restart.

## 4. Apply

```sh
kubectl apply -f deploy/kubernetes/configmap.example.yaml   # after editing
kubectl apply -f deploy/kubernetes/secret.example.yaml      # after editing
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/kubernetes/service.yaml
```

The [`Service`](kubernetes/service.yaml) is a `ClusterIP` exposing port `80` and
forwarding to the container's `8080`. Put an Ingress or gateway in front of it to
receive external traffic, and scrape `/metrics` with Prometheus.

## Metrics

When `METRICS_ENABLED=true`, Prometheus metrics are served at `METRICS_PATH`
(`/metrics` by default) on the same HTTP port. Add a `ServiceMonitor` or
appropriate scrape annotations for your monitoring stack.
