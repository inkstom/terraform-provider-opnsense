// Configure a peer
resource "opnsense_wireguard_client" "example0" {
  enabled = false
  name    = "example0"

  public_key = "/CPjuEdvHJulOIQ56TNyeNHkDJmRCMor4U9k68vMyac="
  psk        = "CJG05xgaLA8RiisoCAmp2U0v329LsIdK1GW4EMc9fmU="

  tunnel_address = [
    "192.168.1.1/32",
    "192.168.4.1/24",
  ]

  server_address = "10.10.10.10"
  server_port    = "1234"
}

// Store the peer's private key for the GUI's peer generator (OPNsense 26.7.3).
// private_key_wo keeps it out of the Terraform plan and state (Terraform 1.11).
// wireguard_asymmetric_key comes from the OJFord/wireguard provider.
resource "wireguard_asymmetric_key" "example1" {
}

resource "opnsense_wireguard_client" "example1" {
  name           = "example1"
  public_key     = wireguard_asymmetric_key.example1.public_key
  tunnel_address = ["192.168.1.2/32"]

  private_key_wo         = wireguard_asymmetric_key.example1.private_key
  private_key_wo_version = 1
}
