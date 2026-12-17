# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/301/405 or different status code, record response headers and body size","directly_call_identifier":"http_method_enum_connect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"CONNECT","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"},"next_movements":[{"id":"http_method_enum_patch_connect","op":"doing"},{"id":"http_method_enum_trace","op":"done"}]}
```

