# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举本机监听端口，识别前端代理与后端服务","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"ss -ltnp 2\u003e/dev/null | head -50; echo ---; ss -lxnp 2\u003e/dev/null | head -20","timeout":15},"identifier":"list_listen_ports"}
```

