# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 DumpNTLMInfo 获取 5 台主机的 NetBIOS/DNS 名与 OS 版本","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for ip in 192.168.56.10 192.168.56.11 192.168.56.12 192.168.56.22 192.168.56.23; do echo \"########## $ip ##########\"; timeout 30 python3 ~/.local/bin/DumpNTLMInfo.py $ip 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography' | head -30; done","timeout":200},"identifier":"ntlm_info_all_hosts"}
```

