---
page_title: "opnsense_firewall_filter Resource - terraform-provider-opnsense"
subcategory: Firewall
description: |-
  Firewall filter rules can be used to restrict or allow traffic from and/or to specific networks as well as influence how traffic should be forwarded
---

# opnsense_firewall_filter (Resource)

Firewall filter rules can be used to restrict or allow traffic from and/or to specific networks as well as influence how traffic should be forwarded

## Example Usage

```terraform
# Define a category for use in filter examples
resource "opnsense_firewall_category" "example" {
  name = "Example Category"
}

# Example 1: Minimal firewall filter with only required attributes
resource "opnsense_firewall_filter" "minimal" {
  interface = {
    interface = ["lan"]
  }

  filter = {
    action    = "pass"
    direction = "in"
    protocol  = "any"
  }
}

# Example 2: Floating firewall rule (applies to all interfaces)
resource "opnsense_firewall_filter" "floating_icmpv6" {
  enabled     = true
  sequence    = 1
  description = "Allow ICMPv6 on all interfaces"

  interface = {
    interface = []
  }

  filter = {
    quick       = true
    action      = "pass"
    direction   = "in"
    protocol    = "IPV6-ICMP"
    ip_protocol = "inet6"
    icmp6_type  = ["echoreq", "echorep", "neighbrsol", "neighbradv"]
  }
}

# Example 4: Typical use case: Allow HTTPS traffic from specific source to web server
resource "opnsense_firewall_filter" "allow_https" {
  enabled     = true
  sequence    = 100
  description = "Allow HTTPS traffic to web server"

  categories = [
    opnsense_firewall_category.example.id,
  ]

  interface = {
    interface = ["wan"]
  }

  filter = {
    quick     = true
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

  stateful_firewall = {
    type = "keep"
  }
}

# Example 5: Comprehensive example with all attributes explicitly configured
resource "opnsense_firewall_filter" "comprehensive" {
  enabled        = true
  sequence       = 200
  no_xmlrpc_sync = false
  description    = "Comprehensive example with all attributes"
  note           = "Requested in change ticket 1234" # OPNsense 26.7.4 and later

  categories = [
    opnsense_firewall_category.example.id,
  ]

  interface = {
    invert = false
    interface = [
      "lan",
      "opt1",
    ]
  }

  filter = {
    quick         = true
    action        = "pass"
    allow_options = false
    direction     = "in"
    ip_protocol   = "inet"
    protocol      = "TCP"

    icmp_type = [
      "echoreq",
      "echorep",
    ]

    source = {
      invert = false
      net    = "192.168.1.0/24"
      port   = "1024-65535"
    }

    destination = {
      invert = false
      net    = "10.0.0.10"
      port   = "https"
    }

    log = true

    tcp_flags = [
      "syn",
      "ack",
    ]

    tcp_flags_out_of = [
      "syn",
      "ack",
      "fin",
      "rst",
    ]

    schedule  = ""
    divert_to = ""
  }

  stateful_firewall = {
    type                 = "keep"
    policy               = ""
    timeout              = 3600
    udp_first_timeout    = 60
    udp_single_timeout   = 30
    udp_multiple_timeout = 60

    adaptive_timeouts = {
      start = 60000
      end   = 120000
    }

    max = {
      states             = 10000
      source_nodes       = 1000
      source_states      = 500
      source_connections = 100

      new_connections = {
        count   = 10
        seconds = 10
      }
    }

    overload_table = ""
    no_pfsync      = false
  }

  # OPNsense 26.7.2 and later
  rate_limiting = {
    packets = 1000
    seconds = 1
  }

  traffic_shaping = {
    shaper         = ""
    reverse_shaper = ""
  }

  source_routing = {
    gateway          = ""
    disable_reply_to = false
    reply_to         = ""
  }

  priority = {
    match         = -1
    set           = 3
    low_delay_set = 4
    match_tos     = "lowdelay"
  }

  internal_tagging = {
    set_local   = "webtraffic"
    match_local = ""
  }
}

# Example 6: Use multiple source and destination networks
resource "opnsense_firewall_filter" "allow_from_multiple_networks" {
  enabled     = true
  sequence    = 100
  description = "Allow from multiple multiple networks"

  categories = [
    opnsense_firewall_category.example.id,
  ]

  interface = {
    interface = ["wan"]
  }

  filter = {
    quick     = true
    action    = "pass"
    direction = "in"
    protocol  = "TCP"

    source = {
      net = "192.168.1.100,opt1,lo0"
    }

    destination = {
      net = "192.168.17.100"
    }

    log = true
  }

  stateful_firewall = {
    type = "keep"
  }
}

# Example 7: Security zone rule: pass traffic leaving WAN only when it came in on LAN (OPNsense 26.7.3 and later)
resource "opnsense_firewall_filter" "zone_lan_to_wan" {
  description = "LAN zone to WAN"

  interface = {
    interface   = ["wan"]
    received_on = ["lan"]
  }

  filter = {
    action    = "pass"
    direction = "out"
    protocol  = "any"
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `filter` (Attributes) (see [below for nested schema](#nestedatt--filter))
- `interface` (Attributes) (see [below for nested schema](#nestedatt--interface))

### Optional

- `categories` (Set of String) For grouping purposes, provide the IDs of multiple groups here to organize items. Defaults to `[]`.
- `description` (String) Optional description here for your reference (not parsed).
- `enabled` (Boolean) Enable this firewall filter rule. Defaults to `true`.
- `internal_tagging` (Attributes) (see [below for nested schema](#nestedatt--internal_tagging))
- `no_xmlrpc_sync` (Boolean) Whether to exclude this item from the HA synchronization process. An already existing item with the same UUID on the synchronization target will not be altered or deleted as long as this is active. Defaults to `false`.
- `note` (String) Add a note to describe why this rule was created or changed. OPNsense 26.7.4 and later; older versions read it back as `""`. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `""`.
- `priority` (Attributes) (see [below for nested schema](#nestedatt--priority))
- `rate_limiting` (Attributes) Maximum packet rate of this rule (pf `max-pkt-rate`). OPNsense 26.7.2 and later; older versions read it back as `-1`. (see [below for nested schema](#nestedatt--rate_limiting))
- `sequence` (Number) Specify the order of this filter rule. Defaults to `1`.
- `source_routing` (Attributes) (see [below for nested schema](#nestedatt--source_routing))
- `stateful_firewall` (Attributes) (see [below for nested schema](#nestedatt--stateful_firewall))
- `traffic_shaping` (Attributes) (see [below for nested schema](#nestedatt--traffic_shaping))

### Read-Only

- `id` (String) UUID of the resource.

<a id="nestedatt--filter"></a>
### Nested Schema for `filter`

Required:

- `action` (String) Choose what to do with packets that match the criteria specified below. Hint: the difference between block and reject is that with reject, a packet (TCP RST or ICMP port unreachable for UDP) is returned to the sender, whereas with block the packet is dropped silently. In either case, the original packet is discarded.
- `direction` (String) Direction of the traffic. The default policy is to filter inbound traffic, which sets the policy to the interface originally receiving the traffic.
- `protocol` (String) The transport protocol that should match, e.g., TCP or UDP. Can contain sub-level configuration like for IMCP.

Optional:

- `allow_options` (Boolean) Whether to allow packets with IP options to pass. Otherwise they are blocked. Defaults to `false`.
- `destination` (Attributes) (see [below for nested schema](#nestedatt--filter--destination))
- `divert_to` (String) Send packets matching this rule to the service specified, when the service is not running, packets will be dropped. OPNsense offers `8000` (Intrusion Detection). Defaults to `""`.
- `icmp6_type` (Set of String) If the transport protocol is `IPV6-ICMP` (with `ip_protocol = "inet6"`), this option allows you to specify the ICMPv6 types. Defaults to `[]`.
- `icmp_type` (Set of String) If the transport protocol is ICMP, this option allows you to specify the ICMP types.
- `ip_protocol` (String) The IP protocol version that should match, e.g., IPv4 or IPv6. Valid values are `inet` (v4), `inet66` (v6) or `inet46` (v4 and/or v6).
- `log` (Boolean) Whether to log packets that are handled by this rule. Defaults to `false`.
- `quick` (Boolean) If a packet matches a rule specifying quick, then that rule is considered the last matching rule and the specified action is taken. When a rule does not have quick enabled, the last matching rule wins. Defaults to `true`.
- `schedule` (String) Rules can also be scheduled to be active at specific days or time ranges, you can create schedules in Firewall ‣ Advanced ‣ Schedules and select one in the rule. If the rule times out the states will be removed and the rule will be skipped. This means, if there is still a matching rule after the scheduled rule that allows the traffic, it will be used instead. Keep this in mind when using scheduled rules, and carefully build the ruleset around them, e.g., with additional block rules.
- `source` (Attributes) (see [below for nested schema](#nestedatt--filter--source))
- `tcp_flags` (Set of String) The TCP flags that must be set this rule to match. Defaults to `[]`.
- `tcp_flags_any` (Boolean) Match TCP packets with any combination of flags (pf `flags any`) instead of only connection openings (`flags S/SA`, the default). Stateless rules on asymmetric paths need it. TCP only, and cannot be combined with `tcp_flags` and `tcp_flags_out_of`. Requires OPNsense 26.7 or later; leave it unset on older versions. Unset keeps the firewall's value (`false` on a new rule).
- `tcp_flags_out_of` (Set of String) The TCP flags that must be cleared for this rule to match. Defaults to `[]`.

<a id="nestedatt--filter--destination"></a>
### Nested Schema for `filter.destination`

Optional:

- `invert` (Boolean) Whether to invert the sense of the match. Defaults to `false`.
- `net` (String) Comma separated list of specify the IP address, CIDR or alias for the destination of the packet for this mapping. For `<INT> net`, enter `<int>` (e.g. `lan`). For `<INT> address`, enter `<int>ip` (e.g. `lanip`). Defaults to `any`.
- `port` (String) Destination port number or well known name (imap, imaps, http, https, ...), for ranges use a dash. Defaults to `""`.


<a id="nestedatt--filter--source"></a>
### Nested Schema for `filter.source`

Optional:

- `invert` (Boolean) Whether to invert the sense of the match. Defaults to `false`.
- `net` (String) Comma separated list of specify the IP address, CIDR or alias for the destination of the packet for this mapping. For `<INT> net`, enter `<int>` (e.g. `lan`). For `<INT> address`, enter `<int>ip` (e.g. `lanip`). Defaults to `any`.
- `port` (String) Source port number or well known name (imap, imaps, http, https, ...), for ranges use a dash. Defaults to `""`.



<a id="nestedatt--interface"></a>
### Nested Schema for `interface`

Optional:

- `interface` (Set of String) The interfaces to apply the filter rule on. Leave empty (`[]`) for a floating rule that applies to all interfaces.
- `invert` (Boolean) Whether to use all but selected interfaces. Defaults to `false`.
- `received_on` (Set of String) Only match packets that were initially received on the selected interfaces or groups. This is mostly relevant for out direction rules when creating a security zone ruleset (OPNsense only accepts it on `out` rules). OPNsense 26.7.3 and later; older versions read it back as `[]`. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `[]`.
- `received_on_invert` (Boolean) Match packets that were not received on the selected interface. OPNsense 26.7.3 and later; older versions read it back as `false`. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `false`.


<a id="nestedatt--internal_tagging"></a>
### Nested Schema for `internal_tagging`

Optional:

- `match_local` (String) Used to specify that packets must already be tagged with the given tag in order to match the rule. Defaults to `""`.
- `set_local` (String) Packets matching this rule will be tagged with the specified string. The tag acts as an internal marker that can be used to identify these packets later on. This can be used, for example, to provide trust between interfaces and to determine if packets have been processed by translation rules. Tags are "sticky", meaning that the packet will be tagged even if the rule is not the last matching rule. Further matching rules can replace the tag with a new one but will not remove a previously applied tag. A packet is only ever assigned one tag at a time. Defaults to `""`.


<a id="nestedatt--priority"></a>
### Nested Schema for `priority`

Optional:

- `low_delay_set` (Number) Used in combination with set priority, packets which have a TOS of lowdelay and TCP ACKs with no data payload will be assigned this priority when offered. Defaults to `-1`.
- `match` (Number) Only match packets which have the given queueing priority assigned. Defaults to `-1`.
- `match_tos` (String) Only match packets which have the given TOS/DSCP marker.
- `set` (Number) Packets matching this rule will be assigned a specific queueing priority. If the packet is transmitted on a vlan(4) interface, the queueing priority will be written as the priority code point in the 802.1Q VLAN header. Defaults to `-1`.


<a id="nestedatt--rate_limiting"></a>
### Nested Schema for `rate_limiting`

Optional:

- `packets` (Number) Maximum number of packets allowed during the configured time interval. Set together with `seconds`. Defaults to `-1` (no limit).
- `seconds` (Number) Time interval in seconds over which the maximum packet rate is measured. Set together with `packets`. Defaults to `-1` (no limit).


<a id="nestedatt--source_routing"></a>
### Nested Schema for `source_routing`

Optional:

- `disable_reply_to` (Boolean) Whether to explicitly disable reply-to for this rule. Defaults to `false`.
- `gateway` (String) Leave as 'default' to use the system routing table. Or choose a gateway to utilize policy based routing. Defaults to `""`.
- `reply_to` (String) Determines how packets route back in the opposite direction (replies), when set to default, packets on WAN type interfaces reply to their connected gateway on the interface (unless globally disabled). A specific gateway may be chosen as well here. This setting is only relevant in the context of a state, for stateless rules there is no defined opposite direction. Defaults to `""`.


<a id="nestedatt--stateful_firewall"></a>
### Nested Schema for `stateful_firewall`

Optional:

- `adaptive_timeouts` (Attributes) (see [below for nested schema](#nestedatt--stateful_firewall--adaptive_timeouts))
- `max` (Attributes) (see [below for nested schema](#nestedatt--stateful_firewall--max))
- `no_pfsync` (Boolean) Whether to prevent states created by this rule to be synced with pfsync. Defaults to `false`.
- `overload_table` (String) Overload table used when max new connections per time interval has been reached. The default virusprot table comes with a default block rule in floating rules, alternatively specify your own table here. Defaults to `""`.
- `policy` (String) How states created by this rule are treated, default (as defined in advanced), floating in which case states are valid on all interfaces or interface bound. Interface bound states are more secure, floating more flexible. Defaults to `""`.
- `timeout` (Number) State Timeout in seconds (TCP only). Defaults to `-1`.
- `type` (String) State tracking mechanism to use, default is full stateful tracking, sloppy ignores sequence numbers, use none for stateless rules. Defaults to `"keep"`.
- `udp_first_timeout` (Number) The state timeout in seconds after the first UDP packet. Defaults to `-1` (system default).
- `udp_multiple_timeout` (Number) The state timeout in seconds if both hosts have sent UDP packets (pf `udp.multiple`). Defaults to `-1` (system default).
- `udp_single_timeout` (Number) The state timeout in seconds if the source host sends more than one UDP packet but the destination host has never sent one back (pf `udp.single`). Defaults to `-1` (system default).

<a id="nestedatt--stateful_firewall--adaptive_timeouts"></a>
### Nested Schema for `stateful_firewall.adaptive_timeouts`

Optional:

- `end` (Number) When reaching this number of state entries, all timeout values become zero, effectively purging all state entries immediately. This value is used to define the scale factor, it should not actually be reached (set a lower state limit). Defaults to `-1`.
- `start` (Number) When the number of state entries exceeds this value, adaptive scaling begins. All timeout values are scaled linearly with factor `(adaptive.end - number of states) / (adaptive.end - adaptive.start)`. Defaults to `-1`.


<a id="nestedatt--stateful_firewall--max"></a>
### Nested Schema for `stateful_firewall.max`

Optional:

- `new_connections` (Attributes) (see [below for nested schema](#nestedatt--stateful_firewall--max--new_connections))
- `source_connections` (Number) Limit the maximum number of simultaneous TCP connections which have completed the 3-way handshake that a single host can make. Defaults to `-1`.
- `source_nodes` (Number) Limits the maximum number of source addresses which can simultaneously have state table entries. Defaults to `-1`.
- `source_states` (Number) Limits the maximum number of simultaneous state entries that a single source address can create with this rule. Defaults to `-1`.
- `states` (Number) Limits the number of concurrent states the rule may create. When this limit is reached, further packets that would create state are dropped until existing states time out. Defaults to `-1`.

<a id="nestedatt--stateful_firewall--max--new_connections"></a>
### Nested Schema for `stateful_firewall.max.new_connections`

Optional:

- `count` (Number) Maximum new connections per host, measured over time. Defaults to `-1`.
- `seconds` (Number) Time interval (seconds) to measure the number of connections. Defaults to `-1`.




<a id="nestedatt--traffic_shaping"></a>
### Nested Schema for `traffic_shaping`

Optional:

- `reverse_shaper` (String) Shape packets using the selected pipe or queue in the reverse rule direction. Defaults to `""`.
- `shaper` (String) Shape packets using the selected pipe or queue in the rule direction. Defaults to `""`.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import opnsense_firewall_filter using the `id`. For example:

```terraform
import {
  to = opnsense_firewall_filter.example
  id = "<opnsense-resource-id>"
}
```

Using `terraform import`, import opnsense_firewall_filter using the `id`. For example:

```console
% terraform import opnsense_firewall_filter.example <opnsense-resource-id>
```