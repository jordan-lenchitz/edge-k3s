output "vm_name" {
  value = google_compute_instance.node.name
}

output "vm_zone" {
  value = google_compute_instance.node.zone
}

output "iap_ssh_command" {
  value = "gcloud compute ssh ${google_compute_instance.node.name} --zone ${google_compute_instance.node.zone} --tunnel-through-iap"
}

output "tunnel_id" {
  value = cloudflare_zero_trust_tunnel_cloudflared.edge.id
}

output "tunnel_token" {
  description = "encrypt this with SOPS into k8s/infra/cloudflared/secret.sops.yaml"
  value       = cloudflare_zero_trust_tunnel_cloudflared.edge.tunnel_token
  sensitive   = true
}

output "hub_url" {
  value = "https://${var.hub_subdomain}.${var.domain}"
}

output "status_url" {
  value = "https://${var.status_subdomain}.${var.domain}"
}
