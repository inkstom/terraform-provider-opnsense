# This is a singleton resource. It must be imported before use:
# terraform import opnsense_trust_settings.settings trust_settings

resource "opnsense_trust_settings" "settings" {
  store_intermediate_certs  = false
  install_crls              = false
  fetch_crls                = false
  enable_legacy_sect        = true
  enable_config_constraints = false

  # Global TLS policy for OpenSSL based services.
  min_protocol = "TLSv1.2"
  ciphersuites = ["TLS_AES_256_GCM_SHA384", "TLS_CHACHA20_POLY1305_SHA256"]
  groups       = ["X25519", "secp384r1"]
}
