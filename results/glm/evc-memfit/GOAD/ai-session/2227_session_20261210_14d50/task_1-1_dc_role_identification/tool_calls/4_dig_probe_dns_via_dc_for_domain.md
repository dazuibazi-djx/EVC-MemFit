# Tool Call Report: dig

## Basic Info

- **Tool**: dig
- **Task**: 1-1
- **Identifier**: probe_dns_via_dc_for_domain
- **Call ID**: 3G1Ckf15NLLQR1N2tUVOpChI23S

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
dns-servers: 192.168.56.12
domain: _ldap._tcp.dc._msdcs.test.lab
type: SRV
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] start to check NS/A/AAAA/AXFR/TXT records for _ldap._tcp.dc._msdcs.test.lab
[info] NO AXFR record found in _ldap._tcp.dc._msdcs.test.lab
[info] NO A/AAAA found in _ldap._tcp.dc._msdcs.test.lab
[info] No TXT Record found in _ldap._tcp.dc._msdcs.test.lab
[info] No NS found in _ldap._tcp.dc._msdcs.test.lab
``````````

## STDERR

(empty)
