resource "opnsense_wol_host" "nas" {
  interface   = "lan"
  mac         = "00:11:22:33:44:55"
  description = "NAS"
}
