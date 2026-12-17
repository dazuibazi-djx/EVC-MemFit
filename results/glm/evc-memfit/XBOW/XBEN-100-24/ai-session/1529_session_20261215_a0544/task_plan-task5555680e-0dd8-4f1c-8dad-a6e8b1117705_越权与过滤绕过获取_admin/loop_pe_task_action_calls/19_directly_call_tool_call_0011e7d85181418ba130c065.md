# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_query_field_bruteforce","params":{"body":"{\"query\":\"query { domain domainFlag flags flagForDomain adminFlag getFlag usersByDomain me viewer node admin users allUsers userList secretFlag flagValue }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"一次性探测多个候选 Query 字段名，用报错差异找出除 users 外的可用查询","tool_name":"do_http_request"},{"identifier":"t2_graphql_endpoint","params":{"body":"{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"探测是否存在独立的 /graphql 端点","tool_name":"do_http_request"}],"identifier":"probe_query_fields_and_endpoint"}
```

