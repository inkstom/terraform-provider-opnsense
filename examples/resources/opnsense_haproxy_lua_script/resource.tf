resource "opnsense_haproxy_lua_script" "hello" {
  name    = "hello"
  content = <<-EOT
    core.register_service("hello", "http", function(applet)
      applet:set_status(200)
      applet:start_response()
      applet:send("hello\n")
    end)
  EOT
}
