variable "gcp_project_id" {
  description = "GCP project id"
  type        = string
}

variable "gcp_region" {
  description = "GCP always-free region (us-east1, us-central1, or us-west1)"
  type        = string
  default     = "us-east1"

  validation {
    condition     = contains(["us-east1", "us-central1", "us-west1"], var.gcp_region)
    error_message = "must be one of the gcp always-free regions: us-east1, us-central1, or us-west1"
  }
}

variable "gcp_zone" {
  description = "GCP zone inside the chosen always-free region"
  type        = string
  default     = "us-east1-b"
}

variable "vm_name" {
  description = "Compute Engine instance name"
  type        = string
  default     = "edge-k3s"
}

variable "boot_disk_size_gb" {
  description = "Boot disk size in GB (must stay <= 30 GB pd-standard for always free)"
  type        = number
  default     = 30

  validation {
    condition     = var.boot_disk_size_gb >= 10 && var.boot_disk_size_gb <= 30
    error_message = "keep boot_disk_size_gb <= 30 to stay inside gcp always-free pd-standard limits"
  }
}

variable "cloudflare_account_id" {
  description = "Cloudflare account id"
  type        = string
}

variable "cloudflare_zone_id" {
  description = "Cloudflare zone id for the target domain"
  type        = string
}

variable "domain" {
  description = "Root domain managed in Cloudflare (e.g. jordan-lenchitz.org)"
  type        = string
  default     = "jordan-lenchitz.org"
}

variable "hub_subdomain" {
  description = "Subdomain for the k3s hub landing page"
  type        = string
  default     = "edge"
}

variable "status_subdomain" {
  description = "Subdomain for the gatus status page"
  type        = string
  default     = "status"
}

variable "admin_email" {
  description = "Email allowed through Cloudflare Access for admin endpoints"
  type        = string
}

variable "enable_access_app" {
  description = "Set false if you prefer managing Cloudflare Access in the Zero Trust UI"
  type        = bool
  default     = true
}
