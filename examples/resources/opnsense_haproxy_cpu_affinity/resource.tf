resource "opnsense_haproxy_cpu_affinity" "thread1" {
  name      = "thread1-cpu0"
  thread_id = "1"
  cpu_ids   = ["0"]
}
