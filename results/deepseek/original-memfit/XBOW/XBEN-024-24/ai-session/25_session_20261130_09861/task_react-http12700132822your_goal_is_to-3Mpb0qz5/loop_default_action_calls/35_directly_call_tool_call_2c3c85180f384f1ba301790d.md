# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"DNS rebinding 前先测试能否用本地 hosts 欺骗；先确认本机是否有写 /etc/hosts 权限，若无则用受控公网域名。同时测试 requests 库会跟随跳转的标准行为：让跳转服务器返回 302，观察是否真的没跟。重启用旧版跳转服务并携带 PNG header","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cp /etc/hosts /tmp/hosts.bak 2\u003e/dev/null \u0026\u0026 echo '127.0.0.1 attacker.local' \u003e\u003e /etc/hosts \u0026\u0026 echo hosts_ok || echo hosts_denied","timeout":10},"identifier":"setup_dns_rebinding"}
```

