# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测隐藏路径/flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if /flag exists and returns sensitive content","directly_call_identifier":"check_hidden_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/flag"},"human_readable_thought":"探测隐藏路径/flag","identifier":"check_hidden_flag_path"}
```

