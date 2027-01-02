#!/usr/bin/env python3
"""Split the requested Go packages (PACKAGES, e.g. "./..." or "./internal/service/firewall/...") into CI test shards.

Prints the shard matrix and appends matrix=<json> to $GITHUB_OUTPUT. Used by the GitHub
test workflows and the Gitea acceptance workflow.
"""
import json, os, sys

# Each shard runs on its own runner with its own OPNsense VM, so
# shards run in parallel while tests within a shard stay serial.
# Long-running suites get a dedicated shard; everything else shares
# "other". Every internal/service/<pkg> directory MUST be assigned
# to a shard — the check below fails the run otherwise.
SHARDS = {
    "firewall": ["firewall"],
    "unbound": ["unbound"],
    "ipsec": ["ipsec"],
    # DHCP, DNS and interface/routing suites, split from "other" so
    # neither shard is about twice as long as the dedicated ones.
    "network": ["dhcrelay", "dnsmasq", "dyndns", "interfaces", "kea",
                "routes", "routing"],
    "other": ["acmeclient", "auth", "bind", "caddy", "captiveportal",
              "chrony", "core", "cron", "crowdsec", "diagnostics",
              "dnscryptproxy", "firewallmap", "freeradius", "haproxy",
              "hostdiscovery", "hwprobe", "ids", "lldpd", "mdnsrepeater",
              "monit", "netbird", "netsnmp", "nginx", "nodeexporter",
              "ntopng", "nut", "openvpn", "postfix", "proxy", "quagga",
              "radvd", "redis", "syslog", "tailscale", "telegraf",
              "trafficshaper", "trust", "udpbroadcastrelay", "wireguard",
              "wol", "zerotier"],
}
# Non-service packages, tested with "other" on full-suite runs.
EXTRA_OTHER = ["./internal/provider/...", "./internal/tools/...",
               "./internal/validators/..."]

assigned = {p for pkgs in SHARDS.values() for p in pkgs}
on_disk = {d for d in os.listdir("internal/service")
           if os.path.isdir(os.path.join("internal/service", d))}
unassigned = sorted(on_disk - assigned)
if unassigned:
    sys.exit("internal/service packages not assigned to any shard: "
             f"{unassigned}. Add them to SHARDS in "
             "scripts/ci/plan-shards.py.")

requested = os.environ["PACKAGES"].split()
matrix = []
if requested == ["./..."]:
    for name, pkgs in SHARDS.items():
        paths = [f"./internal/service/{p}/..." for p in pkgs]
        if name == "other":
            paths += EXTRA_OTHER
        matrix.append({"name": name, "packages": " ".join(paths)})
else:
    services = []
    for path in requested:
        parts = path.split("/")
        if parts[1:3] != ["internal", "service"] or len(parts) < 4:
            sys.exit(f"unexpected package path: {path}")
        services.append(parts[3])
    unknown = sorted(set(services) - assigned)
    if unknown:
        sys.exit(f"requested packages not assigned to any shard: {unknown}")
    for name, pkgs in SHARDS.items():
        hit = [p for p in pkgs if p in services]
        if hit:
            matrix.append({"name": name,
                           "packages": " ".join(f"./internal/service/{p}/..." for p in hit)})

if not matrix:
    sys.exit("no test shards matched the requested packages")
print(json.dumps(matrix, indent=2))
with open(os.environ["GITHUB_OUTPUT"], "a") as f:
    f.write("matrix=" + json.dumps(matrix) + "\n")
