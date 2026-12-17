# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"设 name 为 nginx:80，验证 api/set 触发的 fetch 是否使用 name 作为目标主机，形成 SSRF 到任意主机的链","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"127.0.0.1:32887"},"url":"http://127.0.0.1:32887/name/set"},"identifier":"set_name_self"}
```

