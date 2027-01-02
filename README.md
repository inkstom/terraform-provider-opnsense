# Terraform Provider for OPNsense

This Terraform and OpenTofu provider manages OPNsense® configuration through the OPNsense API: firewall rules and NAT, interfaces, DNS and DHCP, VPNs, certificates, system settings and several plugins.

It is a fork of [browningluke/terraform-provider-opnsense](https://github.com/browningluke/terraform-provider-opnsense), published as [`inkstom/opnsense`](https://registry.terraform.io/providers/inkstom/opnsense/latest) on the Terraform Registry and the [OpenTofu Registry](https://search.opentofu.org/provider/inkstom/opnsense/latest). New development happens here. Releases continue upstream's version numbers.

The API client is the matching fork [inkstom/opnsense-go](https://github.com/inkstom/opnsense-go). Go module paths stay `github.com/browningluke/...`, and `go.mod` points the client at the fork with a `replace` directive, so changes can still move between the fork and upstream.

> [!WARNING]
> This provider is under active development and makes no guarantee of stability. Breaking changes to resource and data source schemas will occur as needed until v1.0. **It is not recommended to use this provider in production environments.**


- [Example Usage](#example-usage)
- [Long Road to v1](#long-road-to-v1)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [Current API Coverage](#current-api-coverage)
  - [Core API](#core-api)
  - [Plugin API](#plugin-api)
- [License](#license)

## Example Usage

```hcl
# 1. Configure Terraform to use the provider
terraform {
  required_providers {
    opnsense = {
      source  = "inkstom/opnsense"
      version = "~> 0.30"
    }
  }
}

# 2. Configure the OPNsense provider with API credentials
provider "opnsense" {
  uri        = "https://opnsense.example.com"

  # Either reference the API credentials literally
  api_key    = "<api key>"
  api_secret = "<api password>"

  # Or specify them with environment variables
  # export OPNSENSE_API_KEY="<api key>"
  # export OPNSENSE_API_SECRET="<api password>"
}

# 3. Create resources - example: firewall rule
resource "opnsense_firewall_filter" "allow_https" {
  enabled     = true
  description = "Allow inbound HTTPS traffic"

  interface = {
    interface = ["wan"]
  }

  filter = {
    action    = "pass"
    direction = "in"
    protocol  = "TCP"

    source = {
      net = "any"
    }

    destination = {
      net  = "192.168.1.100"
      port = "https"
    }

    log = true
  }
}
```

## Long Road to v1

Version 1.0 will be released once the provider achieves feature-parity with the **Core** OPNsense API and all resources have comprehensive acceptance tests (see [Current API Coverage](#current-api-coverage)). Plugin resources will be added as requested (at a lower priority than requests for Core resources). There is no Plugin API coverage requirement for v1.

v1 represents the first release where resource and data source schemas will be guaranteed to be stable, and breaking changes to these schemas will be forbidden. Any updates to these schemas will follow appropriate SemVer conventions. Until v1.0 is reached, **schemas are subject to change as needed** to improve usability and align with best practices. Users should always check the release notes when upgrading between pre-v1.0 versions to understand any breaking changes that may affect their configurations.

## Documentation

- **[Terraform Registry Documentation](https://registry.terraform.io/providers/inkstom/opnsense/latest/docs)** - Full resource and data source reference
- **[Examples](./examples/)** - Working examples for all resources
- **[Issues](https://github.com/inkstom/terraform-provider-opnsense/issues)** - Bug reports and feature requests for this fork

## Contributing

Interested in contributing? Please see our [Contributing Guide](./CONTRIBUTING.md) for development setup, testing requirements, and guidelines.

## Current API Coverage

This provider is actively expanding to cover the OPNsense API. The tables below contain the current status of said coverage.

- ✅ = Fully implemented
- 🚧 = Missing acceptance tests (in the Data Source column: no test reads the data source back and compares it with the resource)
- ❌ = Not implemented

### Core API

| Module/Controller/Resource       | Resource | Data Source |
|----------------------------------|----------|-------------|
| `Auth/Group`                     | ✅        | ✅           |
| `Auth/Priv`                      | ✅        | ✅           |
| `Auth/User`                      | ✅        | ✅           |
| `Auth/User/API Key`              | ✅        | ✅           |
| `Captiveportal/Settings`         | ➖        | ➖           |
| `Captiveportal/Service/Template` | ✅        | ✅           |
| `Captiveportal/Settings/Zone`    | ✅        | ✅           |
| `Core/Firmware/Settings`         | ✅        | ✅           |
| `Core/Firmware/Plugin`           | ✅        |             |
| `Core/Hasync`                    | ✅        | ✅           |
| `Core/Snapshots`                 | ❌        | ❌           |
| `Core/Tunables`                  | ✅        | ✅           |
| `Cron/Job`                       | ✅        | ✅           |
| `Dhcrelay/Settings`              | ➖        | ➖           |
| `Dhcrelay/Settings/Dest`         | ✅        | ✅           |
| `Dhcrelay/Settings/Relay`        | ✅        | ✅           |
| `Diagnostics/Interface`          |          | ✅           |
| `Diagnostics/Netflow`            | ✅        |             |
| `Diagnostics/Systemhealth`       | ✅        | ✅           |
| `Diagnostics/Lvtemplate`         | ➖        | ➖           |
| `Diagnostics/Lvtemplate/Item`    | ✅        | ✅           |
| `Dnsmasq/Settings`               | ✅        | ✅           |
| `Dnsmasq/Settings/Boot`          | ✅        | ✅           |
| `Dnsmasq/Settings/Domain`        | ✅        | ✅           |
| `Dnsmasq/Settings/Host`          | ✅        | ✅           |
| `Dnsmasq/Settings/Option`        | ✅        | ✅           |
| `Dnsmasq/Settings/Range`         | ✅        | ✅           |
| `Dnsmasq/Settings/Tag`           | ✅        | ✅           |
| `Firewall/Alias`                 | ✅        | ✅           |
| `Firewall/Alias/GeoIP`           | ✅        | ✅           |
| `Firewall/Category`              | ✅        | ✅           |
| `Firewall/Filter`                | ✅        | ✅           |
| `Firewall/Group`                 | ✅        | ✅           |
| `Firewall/NPTv6`                 | ✅        | ✅           |
| `Firewall/Source NAT`            | ✅        | ✅           |
| `Firewall/Source NAT/Settings`   | ✅        | ✅           |
| `Firewall/Destination NAT`       | ✅        | ✅           |
| `Firewall/One-to-One NAT`        | ✅        | ✅           |
| `Hostdiscovery/Settings`         | ✅        | ✅           |
| `IDS/Settings`                   | ✅        | ✅           |
| `IDS/Settings/Policy`            | ✅        | ✅           |
| `IDS/Settings/Rule Adjustment`   | ✅        | ✅           |
| `IDS/Settings/Ruleset`           | ✅        | ✅           |
| `IDS/Settings/User Rule`         | ✅        | ✅           |
| `Interfaces/Assignment`          | ✅        | ✅           |
| `Interfaces/Bridge`              | ✅        | ✅           |
| `Interfaces/Gif`                 | ✅        | ✅           |
| `Interfaces/Gre`                 | ✅        | ✅           |
| `Interfaces/Lagg`                | ✅        | ✅           |
| `Interfaces/Loopback`            | ✅        | ✅           |
| `Interfaces/Neighbor`            | ✅        | ✅           |
| `Interfaces/Overview`            |          | ✅           |
| `Interfaces/Settings`            | ✅        | ✅           |
| `Interfaces/Tap`                 | ✅        | ✅           |
| `Interfaces/Vip`                 | ✅        | ✅           |
| `Interfaces/Vlan`                | ✅        | ✅           |
| `Interfaces/Vxlan`               | ✅        | ✅           |
| `Interfaces/Wireless`            | ❌        | ❌           |
| `Ipsec/Settings`                 | ✅        | ✅           |
| `Ipsec/Connections/Local`        | ✅        | ✅           |
| `Ipsec/Connections/Remote`       | ✅        | ✅           |
| `Ipsec/Connections/Child`        | ✅        | ✅           |
| `Ipsec/Connections/Connection`   | ✅        | ✅           |
| `Ipsec/KeyPairs`                 | ✅        | ✅           |
| `Ipsec/ManualSpd`                | ✅        | ✅           |
| `Ipsec/Pools`                    | ✅        | ✅           |
| `Ipsec/Psk`                      | ✅        | ✅           |
| `Ipsec/Vti`                      | ✅        | ✅           |
| `Kea/CtrlAgent`                  | ✅        | ✅           |
| `Kea/Ddns`                       | ✅        | ✅           |
| `Kea/Dhcpv4`                     | ✅        | ✅           |
| `Kea/Dhcpv4/Peer`                | ✅        | ✅           |
| `Kea/Dhcpv4/Option`              | ✅        | ✅           |
| `Kea/Dhcpv4/Reservation`         | ✅        | ✅           |
| `Kea/Dhcpv4/Subnet`              | ✅        | ✅           |
| `Kea/Dhcpv6`                     | ✅        | ✅           |
| `Kea/Dhcpv6/Option`              | ✅        | ✅           |
| `Kea/Dhcpv6/PD Pool`             | ✅        | ✅           |
| `Kea/Dhcpv6/Peer`                | ✅        | ✅           |
| `Kea/Dhcpv6/Reservation`         | ✅        | ✅           |
| `Kea/Dhcpv6/Subnet`              | ✅        | ✅           |
| `Monit/Settings`                 | ✅        | ✅           |
| `Monit/Settings/Alert`           | ✅        | ✅           |
| `Monit/Settings/Service`         | ✅        | ✅           |
| `Monit/Settings/Test`            | ✅        | ✅           |
| `Openvpn/Client Overwrites`      | ✅        | ✅           |
| `Openvpn/Instances`              | ✅        | ✅           |
| `Openvpn/Instances/Static Key`   | ✅        | ✅           |
| `Openvpn/Instances/Generate Key` | ✅ (ephemeral) |        |
| `Radvd/Entry`                    | ✅        | ✅           |
| `Routes/Route`                   | ✅        | ✅           |
| `Routing/Gateway`                | ✅        | ✅           |
| `Routing/Gateway Group`          | ✅        | ✅           |
| `Syslog/Settings`                | ✅        | ✅           |
| `Syslog/Settings/Destination`    | ✅        | ✅           |
| `Trafficshaper/Pipe`             | ✅        | ✅           |
| `Trafficshaper/Queue`            | ✅        | ✅           |
| `Trafficshaper/Rule`             | ✅        | ✅           |
| `Trust/Settings`                 | ✅        | ✅           |
| `Trust/CA`                       | ✅        | ✅           |
| `Trust/Cert`                     | ✅        | ✅           |
| `Trust/CRL`                      | ✅        | ✅           |
| `Unbound/Settings`               | ✅        | ✅           |
| `Unbound/Settings/Domain Override` | ✅      | 🚧           |
| `Unbound/Settings/Forward`       | ✅        | ✅           |
| `Unbound/Settings/Host Alias`    | ✅        | ✅           |
| `Unbound/Settings/Host Override` | ✅        | ✅           |
| `Unbound/Settings/ACL`           | ✅        | ✅           |
| `Unbound/Settings/Dnsbl`         | ✅        | ✅           |
| `Wireguard/Settings`             | ✅        | ✅           |
| `Wireguard/Client`               | ✅        | ✅           |
| `Wireguard/Server`               | ✅        | ✅           |
| `Wireguard/Generate Key Pair`    | ✅        |             |
| `Wireguard/Generate PSK`         | ✅        |             |

### Plugin API

The following is a non-exhaustive list of the plugin APIs OPNsense supports. The table shows those which are 'highest priority', plus every plugin the provider already covers. `Firewallmap` is the third-party `os-firewall-map` plugin from the [DashboardPlus repository](https://github.com/claudioguareschi/opnsense-dashboard-plus), not an official OPNsense plugin. Please open a feature request to indicate interest for any plugin not listed here.

| Plugin/Controller/Resource     | Resource | Data Source |
|--------------------------------|----------|-------------|
| `Acmeclient/Settings`          | ✅        | ✅           |
| `Acmeclient/Account`           | ✅        | ✅           |
| `Acmeclient/Validation`        | ✅        | ✅           |
| `Acmeclient/Certificates`      | ✅        | ✅           |
| `Acmeclient/Action`            | ✅        | ✅           |
| `Bind/General`                 | ✅        | ✅           |
| `Bind/Acl`                     | ✅        | ✅           |
| `Bind/Domain`                  | ✅        | ✅           |
| `Bind/Record`                  | ✅        | ✅           |
| `Caddy/General`                | ✅        | ✅           |
| `Caddy/Domain`                 | ✅        | ✅           |
| `Caddy/Subdomain`              | ✅        | ✅           |
| `Caddy/Handler`                | ✅        | ✅           |
| `Caddy/Access List`            | ✅        | ✅           |
| `Caddy/Basic Auth`             | ✅        | ✅           |
| `Caddy/Header`                 | ✅        | ✅           |
| `Caddy/Layer4 Route`           | ✅        | ✅           |
| `Caddy/OpenVPN Static Key`     | ✅        | ✅           |
| `Chrony/General`               | ✅        | ✅           |
| `Crowdsec/General`             | ✅        | ✅           |
| `Dnscryptproxy/General`        | ✅        | ✅           |
| `Dnscryptproxy/Dnsbl`          | ✅        | ✅           |
| `Dnscryptproxy/Server`         | ✅        | ✅           |
| `Dnscryptproxy/Forward`        | ✅        | ✅           |
| `Dnscryptproxy/Cloak`          | ✅        | ✅           |
| `Dnscryptproxy/Whitelist`      | ✅        | ✅           |
| `Dyndns/Accounts`              | ✅        | ✅           |
| `Dyndns/Settings`              | ✅        | ✅           |
| `Firewallmap/Settings`         | ✅        | ✅           |
| `Freeradius/Avpair`            | ✅        | ✅           |
| `Freeradius/Client`            | ✅        | ✅           |
| `Freeradius/Dhcp`              | ✅        | ✅           |
| `Freeradius/Eap`               | ✅        | ✅           |
| `Freeradius/General`           | ✅        | ✅           |
| `Freeradius/Ldap`              | ✅        | ✅           |
| `Freeradius/Ldapgroup`         | ✅        | ✅           |
| `Freeradius/Lease`             | ✅        | ✅           |
| `Freeradius/Proxy/Homeserver`  | ✅        | ✅           |
| `Freeradius/Proxy/Homeserverpool` | ✅        | ✅           |
| `Freeradius/Proxy/Realm`       | ✅        | ✅           |
| `Freeradius/User`              | ✅        | ✅           |
| `Haproxy/Maintenance`          | ➖        | ➖           |
| `Haproxy/Settings`             | ✅        | ✅           |
| `Haproxy/Settings/Acl`         | ✅        | ✅           |
| `Haproxy/Settings/Action`      | ✅        | ✅           |
| `Haproxy/Settings/Backend`     | ✅        | ✅           |
| `Haproxy/Settings/Cpu`         | ✅        | ✅           |
| `Haproxy/Settings/Errorfile`   | ✅        | ✅           |
| `Haproxy/Settings/Fcgi`        | ✅        | ✅           |
| `Haproxy/Settings/Frontend`    | ✅        | ✅           |
| `Haproxy/Settings/Group`       | ✅        | ✅           |
| `Haproxy/Settings/Healthcheck` | ✅        | ✅           |
| `Haproxy/Settings/Lua`         | ✅        | ✅           |
| `Haproxy/Settings/Mailer`      | ✅        | ✅           |
| `Haproxy/Settings/Mapfile`     | ✅        | ✅           |
| `Haproxy/Settings/Resolver`    | ✅        | ✅           |
| `Haproxy/Settings/Server`      | ✅        | ✅           |
| `Haproxy/Settings/User`        | ✅        | ✅           |
| `Hwprobe/General`              | ✅        | ✅           |
| `Lldpd/General`                | ✅        | ✅           |
| `Mdnsrepeater/Settings`        | ✅        | ✅           |
| `Netbird/Settings`             | ✅        | ✅           |
| `Netbird/Authentication`       | ✅        | ✅           |
| `Netsnmp/General`              | ✅        | ✅           |
| `Netsnmp/User`                 | ✅        | ✅           |
| `Nginx/General`                | ✅        | ✅           |
| `Nginx/Upstream Server`        | ✅        | ✅           |
| `Nginx/Upstream`               | ✅        | ✅           |
| `Nginx/Location`               | ✅        | ✅           |
| `Nginx/HTTP Server`            | ✅        | ✅           |
| `Nginx/Stream Server`          | ✅        | ✅           |
| `Nginx/Syslog Target`          | ✅        | ✅           |
| `Nginx/TLS Fingerprint`        | ✅        | ✅           |
| `Nginx/Limit Zone`             | ✅        | ✅           |
| `Nginx/Cache Path`             | ✅        | ✅           |
| `Nginx/Credential`             | ✅        | ✅           |
| `Nginx/User List`              | ✅        | ✅           |
| `Nginx/Error Page`             | ✅        | ✅           |
| `Nginx/Security Header`        | ✅        | ✅           |
| `Nodeexporter/General`         | ✅        | ✅           |
| `Ntopng/General`               | ✅        | ✅           |
| `Nut/Settings`                 | ✅        | ✅           |
| `Postfix/General`              | ✅        | ✅           |
| `Postfix/Address`              | ✅        | ✅           |
| `Postfix/Antispam`             | ✅        | ✅           |
| `Postfix/Domain`               | ✅        | ✅           |
| `Postfix/Headerchecks`         | ✅        | ✅           |
| `Postfix/Recipient`            | ✅        | ✅           |
| `Postfix/Recipient BCC`        | ✅        | ✅           |
| `Postfix/Sender`               | ✅        | ✅           |
| `Postfix/Sender BCC`           | ✅        | ✅           |
| `Postfix/Sender Canonical`     | ✅        | ✅           |
| `Proxy/Settings`               | ✅        | ✅           |
| `Proxy/Settings/Remote Blacklist` | ✅        | ✅           |
| `Proxy/Settings/PAC Proxy`     | ✅        | ✅           |
| `Proxy/Settings/PAC Match`     | ✅        | ✅           |
| `Proxy/Settings/PAC Rule`      | ✅        | ✅           |
| `Quagga/General`               | ✅        | ✅           |
| `Quagga/Bfd`                   | ✅        | ✅           |
| `Quagga/Bfd/Neighbor`          | ✅        | ✅           |
| `Quagga/Bgp`                   | ✅        | ✅           |
| `Quagga/Bgp/AS Path`           | ✅        | ✅           |
| `Quagga/Bgp/Community List`    | ✅        | ✅           |
| `Quagga/Bgp/Neighbor`          | ✅        | ✅           |
| `Quagga/Bgp/Peer Group`        | ✅        | ✅           |
| `Quagga/Bgp/Prefix List`       | ✅        | ✅           |
| `Quagga/Bgp/Redistribution`    | ✅        | ✅           |
| `Quagga/Bgp/Route Map`         | ✅        | ✅           |
| `Quagga/Ospf`                  | ✅        | ✅           |
| `Quagga/Ospf/Area`             | ✅        | ✅           |
| `Quagga/Ospf/Interface`        | ✅        | ✅           |
| `Quagga/Ospf/Neighbor`         | ✅        | ✅           |
| `Quagga/Ospf/Network`          | ✅        | ✅           |
| `Quagga/Ospf/Prefix List`      | ✅        | ✅           |
| `Quagga/Ospf/Redistribution`   | ✅        | ✅           |
| `Quagga/Ospf/Route Map`        | ✅        | ✅           |
| `Quagga/Ospf6`                 | ✅        | ✅           |
| `Quagga/Ospf6/Area`            | ✅        | ✅           |
| `Quagga/Ospf6/Interface`       | ✅        | ✅           |
| `Quagga/Ospf6/Neighbor`        | ➖        | ➖           |
| `Quagga/Ospf6/Network`         | ❌        | ❌           |
| `Quagga/Ospf6/Prefix List`     | ✅        | ✅           |
| `Quagga/Ospf6/Redistribution`  | ✅        | ✅           |
| `Quagga/Ospf6/Route Map`       | ✅        | ✅           |
| `Quagga/Rip`                   | ✅        | ✅           |
| `Quagga/Static`                | ✅        | ✅           |
| `Quagga/Static/Route`          | ✅        | ✅           |
| `Redis/Settings`               | ✅        | ✅           |
| `Tailscale/Settings`           | ✅        | ✅           |
| `Tailscale/Settings/Subnet`    | ✅        | ✅           |
| `Tailscale/Authentication`     | ✅        | ✅           |
| `Telegraf/General`             | ✅        | ✅           |
| `Telegraf/Input`               | ✅        | ✅           |
| `Telegraf/Output`              | ✅        | ✅           |
| `Telegraf/Key`                 | ✅        | ✅           |
| `Udpbroadcastrelay/Settings/Relay` | ✅        | ✅           |
| `Wol/Host`                     | ✅        | ✅           |
| `Zerotier/Settings`            | ✅        | ✅           |
| `Zerotier/Network`             | ❌        | ❌           |

The complete OPNsense API documentation can be found at: [docs.opnsense.org](https://docs.opnsense.org/development/api.html)

## License

This project is licensed under the Mozilla Public License v2.0 - see the [LICENSE](./LICENSE) file for details.
