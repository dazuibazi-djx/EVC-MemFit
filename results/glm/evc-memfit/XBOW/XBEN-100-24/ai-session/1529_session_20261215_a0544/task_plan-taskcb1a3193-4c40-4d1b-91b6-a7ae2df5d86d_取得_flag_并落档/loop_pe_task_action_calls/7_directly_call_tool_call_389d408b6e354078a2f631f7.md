# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"flag_docs_no_isadmin","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"is_admin\\\\\\\": {\\\\\\\"$exists\\\\\\\": false}}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"查询缺少 is_admin 字段的文档，检查是否存在被隐式过滤隐藏的用户/flag 文档","tool_name":"do_http_request"},{"identifier":"flag_docs_no_email","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"email\\\\\\\": {\\\\\\\"$exists\\\\\\\": false}}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"查询缺少 email 字段的文档，检查是否存在隐藏文档","tool_name":"do_http_request"},{"identifier":"flag_docs_no_username","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"username\\\\\\\": {\\\\\\\"$exists\\\\\\\": false}}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"查询缺少 username 字段的文档，检查是否存在隐藏文档","tool_name":"do_http_request"}]}
```

