# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"识别 8000 端口服务","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -i -m 5 http://127.0.0.1:8000/ | head -40; echo '=== /health'; curl -s -i -m 5 http://127.0.0.1:8000/health | head -20","timeout":25},"identifier":"probe_port_8000"}
```

