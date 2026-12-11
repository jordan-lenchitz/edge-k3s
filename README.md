# edge-k3s

single-node k3s cluster running on a gcp always-free `e2-micro` (1 gb ram, 30 gb disk).

## live

- https://edge.jordan-lenchitz.org and https://k3s.jordan-lenchitz.org (hub)
- https://status.jordan-lenchitz.org (gatus uptime)

## repo layout

- `infra/tofu`: opentofu config for the vm, firewall, and cloudflare tunnel/dns/access
- `clusters/edge`: flux entry point (sops + age)
- `k8s/infra`: pod security standards, network policies, quotas, cloudflared, grafana alloy
- `k8s/apps`: hub deployment and gatus
- `app`: go hub server + distroless dockerfile

## fitting k3s into 1 gb ram

- k3s: `GOMEMLIMIT=420MiB`, built-in add-ons disabled
- flux: source + kustomize only (`GOMEMLIMIT=64MiB`), scaled to 0 at idle
- ingress: outbound `cloudflared` tunnel to clusterip, 0 public inbound ports
- secrets: sops + age in git, decrypted by flux
- swap: lz4 zram (`swappiness=150`, `page-cluster=0`), no disk swapfile
- metrics: grafana alloy scraping node/app metrics to grafana cloud
- gcp: always-free `e2-micro` (`us-east1`, 30 gb hdd, standard tier)

## rough memory usage

- debian 12 + systemd: ~110 mb
- k3s server (sqlite): ~280 mb
- coredns: ~40 mb
- flux (when scaled up): ~120 mb
- cloudflared: ~30 mb
- grafana alloy: ~50 mb
- hub + gatus: ~35 mb

leaves a few hundred mb of headroom at idle before zram is needed.

## bootstrap

1. provision the vm and cloudflare tunnel:

```bash
cd infra/tofu
cp terraform.tfvars.example terraform.tfvars
# set your project id, cloudflare account/zone ids, domain, email
export CLOUDFLARE_API_TOKEN=...
gcloud auth login
gcloud auth application-default login
gcloud config set project <your-project-id>
tofu init
tofu apply
```

2. pull kubeconfig over iap ssh:

```bash
gcloud compute ssh <vm-name> --zone <zone> --tunnel-through-iap -- \
  "sudo cat /etc/rancher/k3s/k3s.yaml" > kubeconfig
```

3. create an age key for sops, put the public key in `.sops.yaml`, and add the private key to the cluster:

```bash
age-keygen -pq=false -o age.key
kubectl create namespace flux-system
kubectl create secret generic sops-age \
  --namespace=flux-system \
  --from-file=age.agekey=age.key
```

4. encrypt the tunnel token (and grafana cloud creds if using monitoring):

```bash
cp k8s/infra/cloudflared/secret.sops.yaml.example k8s/infra/cloudflared/secret.sops.yaml
# paste output of: tofu -chdir=infra/tofu output -raw tunnel_token
sops -e -i k8s/infra/cloudflared/secret.sops.yaml
```

5. bootstrap flux against your fork/clone:

```bash
export GITHUB_TOKEN=...
flux bootstrap github \
  --owner=<your-github-user> \
  --repository=<your-repo> \
  --branch=main \
  --path=clusters/edge \
  --personal \
  --components=source-controller,kustomize-controller
```

## deploys & flux

flux stays scaled to 0 at idle to save cpu on the e2-micro.

for changes under `app/`, wait for the ghcr image build to finish and restart the hub deployment:

```bash
gcloud compute ssh <vm-name> --zone <zone> --tunnel-through-iap -- \
  "sudo k3s kubectl -n apps rollout restart deploy/hub"
```

for manifest changes under `k8s/` or `clusters/`, scale flux up to reconcile and back down once applied:

```bash
gcloud compute ssh <vm-name> --zone <zone> --tunnel-through-iap -- \
  "sudo k3s kubectl -n flux-system scale deploy source-controller kustomize-controller --replicas=1"

gcloud compute ssh <vm-name> --zone <zone> --tunnel-through-iap -- \
  "sudo k3s kubectl -n flux-system scale deploy source-controller kustomize-controller --replicas=0"
```
