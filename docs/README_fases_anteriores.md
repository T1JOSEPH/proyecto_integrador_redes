
# Integrative Project: Network Infrastructure and Enterprise Platform

## 1. Project Description

We are a group of Information Systems Engineering students at Universidad Internacional del Ecuador (UIDE). In this project, we aim to design a technological solution for a company with two sites that needs to improve communication between its employees.

Our proposal is to plan a network infrastructure that connects both sites, together with an internal enterprise chat application and an authentication service to control user access.

## 2. Objective

To design an enterprise platform that enables communication between two sites, keeps network resources organized, and includes security measures to protect information.

## 3. Team Members

- **José Vaca:** General coordination and planning of the Go application.
- **Pedro Cañar:** Research on networking and infrastructure, as well as security and authentication.
- **Dehivid Salgado:** Statistics, research, and social analysis.

## 4. Planned Technologies

- **OpenWrt:** Network infrastructure management.
- **VLAN:** Separation of devices into different groups.
- **VLSM:** IP address allocation according to network requirements.
- **OSPF:** Dynamic routing and communication between sites.
- **DHCP:** Automatic IP address assignment.
- **NAT and Firewall:** Network services and access controls.
- **Go:** Development of the enterprise application.
- **FastAPI:** Development of the authentication service.
- **Git and GitHub:** Organization and version control of project files.

## 5. Repository Structure

```text
proyecto_integrador_redes/
│
├── README.md
│
├── app-go/
│
├── auth-service/
│
├── network/
│   ├── packet-tracer/
│   ├── configs/
│   ├── diagrams/
│   └── addressing/
│
├── research/
│
└── docs/
    ├── Informe_Fase2.pdf
    ├── tabla_direccionamiento.md
    ├── matriz_pruebas.md
    └── evidencias/
```

## 6. Project Development Phases

### Phase 1 – Planning and Analysis

During this phase, the team defined the project context, identified the company's needs, selected the proposed technological solution, identified the users, and distributed responsibilities.

### Phase 2 – IPv4 Network Prototype

The second phase focuses on implementing and testing an IPv4 network prototype using Cisco Packet Tracer.

The network consists of two interconnected sites:

- Site A: R-SiteA, SW-SiteA, PC-A1 and PC-A2.
- Site B: R-SiteB, SW-SiteB, PC-B1 and PC-B2.

The prototype uses the IPv4 address block 10.10.0.0/16 and VLSM subnetting.

**Implemented components:**
- Router and switch basic configuration.
- IPv4 addressing using VLSM.
- DHCP configuration for both user networks.
- Temporary static routing between the two sites.
- SSH for secure device administration.
- Initial connectivity tests between network devices and sites.

**Pending components:**
- VLAN configuration and 802.1Q trunks.
- Router-on-a-Stick.
- EtherChannel and RSTP.
- OSPF dynamic routing.
- NAT and firewall configuration.
- Migration to OpenWrt.

### 7. IPv4 Addressing Plan

The network uses the 10.10.0.0/16 address block.

| Network | Network Address | Prefix |
|---|---|---|
| Site A Users | 10.10.0.0 | /25 |
| Site B Users | 10.10.0.128 | /25 |
| Site A Servers | 10.10.1.0 | /26 |
| Site B Servers | 10.10.1.64 | /26 |
| Site A Management | 10.10.1.128 | /27 |
| Site B Management | 10.10.1.160 | /27 |
| Router-to-Router Link | 10.10.1.192 | /30 |

The addressing plan reserves additional space for future network expansion.

### 8. Network Testing

The Phase 2 prototype includes preliminary tests to evaluate:

- Connectivity between PCs and their gateways.
- DHCP address assignment.
- Communication between devices within each site.
- Connectivity between Site A and Site B.
- Static routing.
- SSH remote administration.

OSPF, NAT, firewall and server VLAN tests remain pending.

Test results and supporting screenshots are documented in the `docs/` directory.

### 9. Security Considerations

The project includes secure device administration through SSH.

Sensitive credentials must not be published in the repository. Passwords in configuration files and documentation must be replaced with `<redacted>`.

Private RSA keys and real authentication credentials must never be uploaded.

### 10. Documentation and Deliverables

The `docs/` directory contains the project documentation:

- **Informe_Fase2.pdf:** Phase 2 progress report.
- **tabla_direccionamiento.md:** IPv4 addressing and VLSM information.
- **matriz_pruebas.md:** Network testing procedures and results.
- **evidencias/:** Screenshots supporting network implementation and testing.

The `network/` directory contains Packet Tracer files, device configurations, diagrams and addressing resources.

### 11. Project Repository

GitHub Repository:

https://github.com/T1JOSEPH/proyecto_integrador_redes

This repository stores the project files, technical documentation, network configurations and development progress.

## 12. Current Scope

The project is being developed progressively through different phases.

Phase 1 established the project context and planning.

Phase 2 develops the IPv4 network prototype in Cisco Packet Tracer, including VLSM, DHCP, static routing and SSH.

Future phases will focus on dynamic routing with OSPF, VLAN implementation, network security, the enterprise chat application in Go, and the FastAPI authentication service.

## 13. References

- Moy, J. (1998). *OSPF version 2 (RFC 2328).* RFC Editor. https://doi.org/10.17487/RFC2328
- OpenWrt Project. (n.d.). *OpenWrt documentation.* https://openwrt.org/docs/start
