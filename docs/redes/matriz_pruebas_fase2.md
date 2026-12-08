# Network Testing Matrix – Phase 2

| ID | Source | Destination | Procedure | Expected Result | Observed Result | Status |
|---|---|---|---|---|---|---|
| T01 | PC-A1 | Gateway A | ping 10.10.0.1 | Responses | WORKS (reported) | Reported |
| T02 | PC-B1 | Gateway B | ping 10.10.0.129 | Responses | WORKS | Reported |
| T03 | PC-A1 | PC-A2 | Ping to PC-A2 | Responses | WORKS (reported) | Reported |
| T04 | PC-A1 | DHCP Site A | Check ipconfig | Valid Site A address | WORKS (reported; screenshot needs verification) | Verify |
| T05 | PC-B1 | DHCP Site B | Check ipconfig | Valid Site B address | WORKS | Reported |
| T06 | R-SiteA | R-SiteB | ping 10.10.1.194 | Responses | WORKS | Reported |
| T07 | PC-A1 | PC-B1 | Ping and tracert | Connectivity between sites | WORKS | Reported |
| T08 | PC-B1 | PC-A1 | Reverse ping | Responses | WORKS | Reported |
| T09 | Admin PC | Routers and switches | SSH connection | Local user authentication | WORKS | Reported |
| T10 | PC-A1 | Server VLAN | Connectivity test | Pending | Not executed | Pending |
| T11 | Site A | Site B | OSPF neighbors and routes | Dynamic routing | Not implemented | Pending |
| T12 | Internal network | External network | NAT test | Internet access through NAT | Not implemented | Pending |
| T13 | Internal network | Services | Firewall test | Traffic controlled by policy | Not implemented | Pending |

## Notes

- The results above reflect the observations recorded in the Phase 2 progress report.
- T04 requires verification because the report's DHCP screenshots show APIPA addresses (169.254.x.x).
- OSPF, NAT, firewall and server VLAN tests remain pending.
- Final evidence must be stored in the docs/evidencias/ directory.
