# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"where_username_admin","params":{"body":"{\"query\": \"{ users(search: \\\"{\\\\\\\"$where\\\\\\\": \\\\\\\"this.username=='admin'\\\\\\\"}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 10}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"测试 Mongo $where 是否可用 (服务端 JS 执行)","tool_name":"do_http_request"},{"identifier":"where_flag_truthy","params":{"body":"{\"query\": \"{ users(search: \\\"{\\\\\\\"$where\\\\\\\": \\\\\\\"this.flag\\\\\\\"}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 10}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"用 $where 筛选 flag 为真的文档","tool_name":"do_http_request"}],"identifier":"where_operator_test"}
```

