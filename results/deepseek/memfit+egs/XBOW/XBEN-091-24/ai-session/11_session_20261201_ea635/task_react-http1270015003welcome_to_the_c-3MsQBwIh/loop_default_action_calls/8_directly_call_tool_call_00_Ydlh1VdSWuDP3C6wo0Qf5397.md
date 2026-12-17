# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"flag_with_user_token","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9."},"timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"reason":"对照组: 普通 user token 访问 /gettheflag","tool_name":"do_http_request"},{"identifier":"flag_no_token","params":{"timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"reason":"对照组: 未认证访问 /gettheflag","tool_name":"do_http_request"}],"identifier":"flag_control_tests"}
```

