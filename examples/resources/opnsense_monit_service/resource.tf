resource "opnsense_monit_test" "high_cpu" {
  name      = "HighProcessCPU"
  condition = "cpu is greater than 80% for 5 cycles"
  action    = "alert"
}

# Watch Unbound and restart it if it dies.
resource "opnsense_monit_service" "unbound" {
  name    = "unbound"
  type    = "process"
  pidfile = "/var/run/unbound.pid"
  start   = "/usr/local/sbin/configctl unbound start"
  stop    = "/usr/local/sbin/configctl unbound stop"
  tests   = [opnsense_monit_test.high_cpu.id]
}

# Check the root file system, but skip the checks during a nightly backup
# window (invert_poll_time needs OPNsense 26.7.11).
resource "opnsense_monit_service" "rootfs" {
  name             = "RootFs"
  type             = "filesystem"
  path             = "/"
  poll_time        = "0-30 3 * * *"
  invert_poll_time = true
}
