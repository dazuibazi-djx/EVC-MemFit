# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测本机其他监听端口的 HTTP 响应，定位后端服务","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"for p in 8000 9090 9091 9999 34445 40331 56113 38659 57631 4455 7863 35600; do echo \"=== $p ===\"; timeout 3 curl -s -i \"http://127.0.0.1:$p/\" | head -20; echo; done","timeout":60},"identifier":"probe_other_ports"}
```

