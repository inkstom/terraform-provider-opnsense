resource "opnsense_nginx_user_list" "admins" {
  name  = "admins"
  users = [opnsense_nginx_credential.alice.id]
}
