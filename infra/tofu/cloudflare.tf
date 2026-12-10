resource "random_id" "tunnel_secret" {
  byte_length = 35
}

resource "cloudflare_zero_trust_tunnel_cloudflared" "edge" {
  account_id = var.cloudflare_account_id
  name       = var.vm_name
  secret     = random_id.tunnel_secret.b64_std
  config_src = "cloudflare"
}

resource "cloudflare_zero_trust_tunnel_cloudflared_config" "edge" {
  account_id = var.cloudflare_account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.edge.id

  config {
    ingress_rule {
      hostname = "${var.hub_subdomain}.${var.domain}"
      service  = "http://hub.apps.svc.cluster.local:8080"
    }

    ingress_rule {
      hostname = "k3s.${var.domain}"
      service  = "http://hub.apps.svc.cluster.local:8080"
    }

    ingress_rule {
      hostname = "admin.${var.domain}"
      service  = "http://hub.apps.svc.cluster.local:8080"
    }

    ingress_rule {
      hostname = "${var.status_subdomain}.${var.domain}"
      service  = "http://gatus.apps.svc.cluster.local:8080"
    }

    # mandatory catch-all
    ingress_rule {
      service = "http_status:404"
    }
  }
}

resource "cloudflare_record" "hub" {
  zone_id = var.cloudflare_zone_id
  name    = var.hub_subdomain
  type    = "CNAME"
  content = cloudflare_zero_trust_tunnel_cloudflared.edge.cname
  proxied = true
  ttl     = 1
}

resource "cloudflare_record" "k3s" {
  zone_id = var.cloudflare_zone_id
  name    = "k3s"
  type    = "CNAME"
  content = cloudflare_zero_trust_tunnel_cloudflared.edge.cname
  proxied = true
  ttl     = 1
}

resource "cloudflare_record" "admin" {
  zone_id = var.cloudflare_zone_id
  name    = "admin"
  type    = "CNAME"
  content = cloudflare_zero_trust_tunnel_cloudflared.edge.cname
  proxied = true
  ttl     = 1
}

resource "cloudflare_record" "status" {
  zone_id = var.cloudflare_zone_id
  name    = var.status_subdomain
  type    = "CNAME"
  content = cloudflare_zero_trust_tunnel_cloudflared.edge.cname
  proxied = true
  ttl     = 1
}

# zero-trust access app ready for future admin/internal dashboards (e.g. admin.<domain>)
resource "cloudflare_zero_trust_access_application" "admin" {
  count            = var.enable_access_app ? 1 : 0
  account_id       = var.cloudflare_account_id
  name             = "${var.vm_name}-admin"
  domain           = "admin.${var.domain}"
  type             = "self_hosted"
  session_duration = "24h"
}

resource "cloudflare_zero_trust_access_policy" "admin_allow" {
  count          = var.enable_access_app ? 1 : 0
  account_id     = var.cloudflare_account_id
  application_id = cloudflare_zero_trust_access_application.admin[0].id
  name           = "allow-owner"
  precedence     = 1
  decision       = "allow"

  include {
    email = [var.admin_email]
  }
}
