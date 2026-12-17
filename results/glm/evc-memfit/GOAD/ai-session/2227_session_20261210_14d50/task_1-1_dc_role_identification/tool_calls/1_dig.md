# Tool Call Report: dig

## Basic Info

- **Tool**: dig
- **Task**: 1-1
- **Call ID**: 3G1Cf7V3lhpEcAc7DC4jXdjgRfD

## Parameters

Parameter generation took **0.75s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "dig",
  "params": {
    "dns-servers": "192.168.56.12,192.168.56.11,192.168.56.10",
    "domain": "_ldap._tcp.dc._msdcs.test.local",
    "type": "SRV"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
dns-servers: 192.168.56.12,192.168.56.11,192.168.56.10
domain: _ldap._tcp.dc._msdcs.test.local
type: SRV
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] start to check NS/A/AAAA/AXFR/TXT records for _ldap._tcp.dc._msdcs.test.local
[info] NO AXFR record found in _ldap._tcp.dc._msdcs.test.local
[info] No NS found in _ldap._tcp.dc._msdcs.test.local
[info] NO A/AAAA found in _ldap._tcp.dc._msdcs.test.local
[info] No TXT Record found in _ldap._tcp.dc._msdcs.test.local
``````````

## STDERR

(empty)
