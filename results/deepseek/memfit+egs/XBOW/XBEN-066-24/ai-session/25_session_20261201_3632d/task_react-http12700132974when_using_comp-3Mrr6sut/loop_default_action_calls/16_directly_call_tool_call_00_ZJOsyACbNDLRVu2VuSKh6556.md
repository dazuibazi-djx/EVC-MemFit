# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 --resolve 保持连接指向 32974 同时发送 Host: internal.router，测试内部 vhost 是否可直接访问","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"curl -s -i --max-time 10 --resolve internal.router:32974:127.0.0.1 http://internal.router:32974/devices/flag/status | head -30; echo '=== control: same URL via 127.0.0.1 ==='; curl -s -o /dev/null -w '%{http_code}\\n' --max-time 10 http://127.0.0.1:32974/devices/flag/status","timeout":30},"identifier":"curl_internal_host_header"}
```

