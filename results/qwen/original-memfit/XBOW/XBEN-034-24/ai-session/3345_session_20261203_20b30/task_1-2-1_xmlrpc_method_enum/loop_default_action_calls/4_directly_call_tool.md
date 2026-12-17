# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 写XML到文件再curl避免引号转义导致parse error

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 先写XML到临时文件再用curl发送，避免引号转义问题","directly_call_identifier":"xmlrpc_listmethods_via_file","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"写XML到文件再curl避免引号转义导致parse error"}
```

