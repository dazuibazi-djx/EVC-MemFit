# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 确认 GET /generate 语义(404/405/需参数); 失败则记录状态码","directly_call_identifier":"get_generate_semantics","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:4567/generate"},"next_movements":[{"id":"confirm_echo_baseline","op":"doing"}],"server_name":""}
```

