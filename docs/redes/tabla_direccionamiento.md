# IPv4 Addressing Table – Phase 2

## General Information

- Project: Integrative Project – Network Infrastructure
- Phase: Phase 2 – IPv4 Prototype
- Base Network: 10.10.0.0/16
- Routing: Temporary static routing
- Sites: Site A and Site B

## VLSM Addressing Plan

| Purpose | Hosts | Network/Prefix | Subnet Mask | Usable Range | Broadcast | Gateway | Status |
|---|---:|---|---|---|---|---|---|
| Site A Users | 100 | 10.10.0.0/25 | 255.255.255.128 | 10.10.0.1–10.10.0.126 | 10.10.0.127 | 10.10.0.1 | Active |
| Site B Users | 100 | 10.10.0.128/25 | 255.255.255.128 | 10.10.0.129–10.10.0.254 | 10.10.0.255 | 10.10.0.129 | Active |
| Site A Servers | 50 | 10.10.1.0/26 | 255.255.255.192 | 10.10.1.1–10.10.1.62 | 10.10.1.63 | 10.10.1.1 | Reserved |
| Site B Servers | 50 | 10.10.1.64/26 | 255.255.255.192 | 10.10.1.65–10.10.1.126 | 10.10.1.127 | 10.10.1.65 | Reserved |
| Site A Management | 20 | 10.10.1.128/27 | 255.255.255.224 | 10.10.1.129–10.10.1.158 | 10.10.1.159 | 10.10.1.129 | Reserved |
| Site B Management | 20 | 10.10.1.160/27 | 255.255.255.224 | 10.10.1.161–10.10.1.190 | 10.10.1.191 | 10.10.1.161 | Reserved |
| Router-to-Router | 2 | 10.10.1.192/30 | 255.255.255.252 | 10.10.1.193–10.10.1.194 | 10.10.1.195 | N/A | Active |

## Static Device Addresses

| Device | Interface | IP Address |
|---|---|---|
| R-SiteA | GigabitEthernet0/0 | 10.10.0.1/25 |
| R-SiteA | GigabitEthernet0/1 | 10.10.1.193/30 |
| R-SiteB | GigabitEthernet0/0 | 10.10.0.129/25 |
| R-SiteB | GigabitEthernet0/1 | 10.10.1.194/30 |
| SW-SiteA | VLAN 1 | 10.10.0.5/25 |
| SW-SiteB | VLAN 1 | 10.10.0.133/25 |

Switch management on VLAN 1 is temporary.

## DHCP Configuration

| Site | DHCP Pool | Network | Gateway | Excluded Range |
|---|---|---|---|---|
| Site A | USUARIOS_A | 10.10.0.0/25 | 10.10.0.1 | 10.10.0.1–10.10.0.10 |
| Site B | USUARIOS_B | 10.10.0.128/25 | 10.10.0.129 | 10.10.0.129–10.10.0.138 |

Note: Client addresses must be verified against the Packet Tracer simulation.

## Future Address Allocation

The remaining address space from 10.10.1.196 onward is reserved for future growth.
