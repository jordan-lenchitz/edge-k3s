locals {
  vm_tags = ["edge-k3s"]
}

# dedicated least-privilege service account (no default editor role)
resource "google_service_account" "node" {
  account_id   = "${var.vm_name}-node"
  display_name = "edge-k3s node"
}

# allow SSH strictly through Google IAP (35.235.240.0/20) so port 22 is never open to the public internet
resource "google_compute_firewall" "allow_iap_ssh" {
  name    = "${var.vm_name}-allow-iap-ssh"
  network = "default"

  allow {
    protocol = "tcp"
    ports    = ["22"]
  }

  source_ranges = ["35.235.240.0/20"]
  target_tags   = local.vm_tags
}

# block all other inbound traffic explicitly (cloudflared dials outbound only)
resource "google_compute_firewall" "deny_all_ingress" {
  name     = "${var.vm_name}-deny-ingress"
  network  = "default"
  priority = 65000

  deny {
    protocol = "all"
  }

  source_ranges = ["0.0.0.0/0"]
  target_tags   = local.vm_tags
}

resource "google_compute_instance" "node" {
  name                      = var.vm_name
  machine_type              = "e2-micro"
  zone                      = var.gcp_zone
  tags                      = local.vm_tags
  allow_stopping_for_update = true

  boot_disk {
    initialize_params {
      image = "debian-cloud/debian-12"
      # pd-standard (HDD) is required for always free; pd-balanced/pd-ssd get billed
      type = "pd-standard"
      size = var.boot_disk_size_gb
    }
  }

  network_interface {
    network = "default"
    access_config {
      # STANDARD tier gives 200 GB/mo free egress vs 1 GB/mo on PREMIUM.
      # ephemeral IP is fine because cloudflared dials out and handles DNS.
      network_tier = "STANDARD"
    }
  }

  metadata = {
    enable-oslogin = "TRUE"
    user-data = templatefile("${path.module}/cloud-init.yaml.tftpl", {
      hostname = var.vm_name
    })
  }

  service_account {
    email  = google_service_account.node.email
    scopes = ["https://www.googleapis.com/auth/devstorage.read_only"]
  }

  shielded_instance_config {
    enable_secure_boot          = true
    enable_vtpm                 = true
    enable_integrity_monitoring = true
  }

  scheduling {
    automatic_restart   = true
    on_host_maintenance = "MIGRATE"
    preemptible         = false
  }
}
