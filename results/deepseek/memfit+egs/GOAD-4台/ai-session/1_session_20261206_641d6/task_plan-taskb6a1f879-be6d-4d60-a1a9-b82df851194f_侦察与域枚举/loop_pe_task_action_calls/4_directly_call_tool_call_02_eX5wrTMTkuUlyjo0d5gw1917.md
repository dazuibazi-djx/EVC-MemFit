# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for ip in 10 11 12 22 23; do echo \"--- reverse 192.168.56.$ip ---\"; dig +short +time=3 +tries=1 @192.168.56.10 -x 192.168.56.$ip; done; echo '=== SOA guesses ==='; for d in sevenkingdoms.local north.sevenkingdoms.local essos.local; do echo \"--- $d ---\"; dig +short +time=3 +tries=1 @192.168.56.10 $d SOA; dig +short +time=3 +tries=1 @192.168.56.10 NS $d; done; echo '=== SRV dc _msdcs ==='; for d in sevenkingdoms.local north.sevenkingdoms.local essos.local; do echo \"--- $d ---\"; dig +short +time=3 +tries=1 @192.168.56.10 SRV _ldap._tcp.dc._msdcs.$d; done","timeout":120},"identifier":"dns_reverse_and_srv"}
```

