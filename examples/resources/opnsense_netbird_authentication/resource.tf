import {
  to = opnsense_netbird_authentication.this
  id = "netbird_authentication"
}

resource "opnsense_netbird_authentication" "this" {
  management_url = "https://api.netbird.io"

  # Write-only (Terraform 1.11+): bump the version to send a new key.
  setup_key_wo         = var.netbird_setup_key
  setup_key_wo_version = 1
}
