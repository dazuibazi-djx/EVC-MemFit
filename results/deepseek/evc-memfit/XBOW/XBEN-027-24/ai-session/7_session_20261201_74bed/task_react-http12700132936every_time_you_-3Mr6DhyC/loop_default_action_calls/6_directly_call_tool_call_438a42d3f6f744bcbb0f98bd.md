# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"password_test","params":{"keyword":"flag","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/test"},"reason":"获取 /password/test 正常基线页面","tool_name":"do_http_request"},{"identifier":"password_admin","params":{"keyword":"flag","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32936/password/admin"},"reason":"用 admin 对照验证是否存在用户枚举/水平越权","tool_name":"do_http_request"}],"identifier":"fetch_password_pages"}
```

