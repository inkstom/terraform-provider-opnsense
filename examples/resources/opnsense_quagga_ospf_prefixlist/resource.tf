# Entries with the same name form one prefix list
resource "opnsense_quagga_ospf_prefixlist" "lan" {
  name    = "lan-nets"
  number  = 10
  action  = "permit"
  network = "192.0.2.0/24 le 28"
}
