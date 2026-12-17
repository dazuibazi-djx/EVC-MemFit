# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"重放含 JSFuck payload 的报文，验证 XSS 过关并提取 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet-file":"/tmp/jsf/req.http","regexp-match":"flag\\{[^}]*\\}|solution-text.{0,150}","save-packet":true,"timeout":15},"identifier":"replay_jsfuck_packet"}
```

