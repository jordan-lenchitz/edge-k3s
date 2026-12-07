# edge-k3s

single-node k3s cluster on a gcp always-free e2-micro vm (1 gb ram, 30 gb hdd) for $0/month

## links

- https://edge.jordan-lenchitz.org and https://k3s.jordan-lenchitz.org (hub page served from this cluster)
- https://status.jordan-lenchitz.org (gatus uptime page)
- https://resume.jordanlenchitz.org (resume)
- https://jordanlenchitz.fyi and https://jordanlenchitz.fyi/3D (2d & 3d collatz tree visualizers)
- https://jordanlenchitz.xyz (fun / chaos)

## layout

- infra/tofu: opentofu for the us-east1 e2-micro vm, firewall rules, and cloudflare tunnel + dns + access
- clusters/edge: flux cd gitops entry point with sops + age decryption
- k8s/infra: pod security standards, network policies, resource quotas, cloudflared, grafana alloy
- k8s/apps: tiny go hub page and gatus
- app: source and distroless dockerfile for the hub container

## the rules of 1 gb kubernetes

- flux cd trimmed to source and kustomize controllers (~80 mb, with `GOMEMLIMIT=64MiB`)
- k3s installed with traefik, servicelb, metrics-server, local-storage, cloud-controller, and built-in helm-controller disabled (`GOMEMLIMIT=420MiB`)
- cloudflared runs inside the cluster over an outbound tunnel straight to clusterip services
- sops + age keeps encrypted secrets right in git and flux decrypts them in memory
- 100% lz4 zram with `vm.swappiness=150` and `vm.page-cluster=0` (no HDD swapfile, avoiding 22-IOPS pd-standard freezes)
- grafana alloy scrapes node + app metrics (~50 mb) and remote-writes to grafana cloud free tier
- gcp always-free settings locked down in tofu: us-east1, pd-standard 30 gb, standard network tier (200 gb/mo free egress), ephemeral ip

## ram budget

- debian 12 + systemd: ~110 mb
- k3s server (sqlite): ~280 mb
- coredns + local-path: ~45 mb
- flux cd: ~120 mb
- cloudflared: ~30 mb
- grafana alloy: ~50 mb
- hub + gatus: ~35 mb

~300+ mb free headroom on a 1 gb box before zram kicks in

## bootstrap

1. provision the vm and cloudflare tunnel

```bash
cd infra/tofu
cp terraform.tfvars.example terraform.tfvars
# fill in project id, cloudflare account/zone ids, domain, email
export CLOUDFLARE_API_TOKEN=...
tofu init
tofu apply
```

2. grab kubeconfig over iap ssh

```bash
gcloud compute ssh edge-k3s --zone us-east1-b --tunnel-through-iap -- "sudo cat /etc/rancher/k3s/k3s.yaml" > kubeconfig
```

3. generate an age key for sops, put the public key in .sops.yaml, and load the private key into the cluster

```bash
age-keygen -pq=false -o age.key
kubectl create namespace flux-system
kubectl create secret generic sops-age \
  --namespace=flux-system \
  --from-file=age.agekey=age.key
```

4. encrypt the cloudflared tunnel token (and grafana cloud creds when ready)

```bash
cp k8s/infra/cloudflared/secret.sops.yaml.example k8s/infra/cloudflared/secret.sops.yaml
# paste output of: tofu -chdir=infra/tofu output -raw tunnel_token
sops -e -i k8s/infra/cloudflared/secret.sops.yaml
```

5. bootstrap flux

```bash
export GITHUB_TOKEN=...
flux bootstrap github \
  --owner=jordan-lenchitz \
  --repository=edge-k3s \
  --branch=main \
  --path=clusters/edge \
  --personal \
  --components=source-controller,kustomize-controller
```

## on-demand flux

on a 0.25 vcpu `e2-micro` vm, keeping `source-controller` and `kustomize-controller` scaled to `0` at idle leaves plenty of headroom for `cloudflared`, `hub`, `gatus`, and `coredns`. whenever you push k8s manifest changes to `main` and want flux to reconcile, scale them up briefly and back down once applied:

```bash
# scale up to reconcile latest main
gcloud compute ssh edge-k3s --zone us-east1-b --tunnel-through-iap -- \
  "sudo k3s kubectl -n flux-system scale deploy source-controller kustomize-controller --replicas=1"

# scale back down once reconciled
gcloud compute ssh edge-k3s --zone us-east1-b --tunnel-through-iap -- \
  "sudo k3s kubectl -n flux-system scale deploy source-controller kustomize-controller --replicas=0"
```
