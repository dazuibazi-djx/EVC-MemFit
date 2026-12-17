# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试对 DC01 的匿名 RPC 端点与 SAMR 枚举能力","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad; echo '##### rpcdump anonymous 192.168.56.10 #####'; timeout 60 python3 ~/.local/bin/rpcdump.py @192.168.56.10 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography' | head -25; echo; echo '##### samrdump anonymous 192.168.56.10 #####'; timeout 60 python3 ~/.local/bin/samrdump.py @192.168.56.10 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography' | head -40","timeout":180},"identifier":"rpc_anon_probe_dc01"}
```

