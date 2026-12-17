# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_route_fuzz2","params":{"concurrent":6,"fuzztag":true,"max-body-size":250,"max-requests":18,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/api/domain","/api/domains/1","/domain","/domains/list","/admin/users","/api/admin/users","/users/admin","/user/admin","/api/users/admin","/api/user/admin","/api/schema","/api/graphql","/api/config","/config","/debugger","/api/users/1","/api/v1/domain","/api/flag/list"]}},"reason":"扩展路径枚举，寻找 domain/flag 相关隐藏路由","tool_name":"do_http_request"},{"identifier":"t2_mutation_probe","params":{"body":"{\"query\":\"mutation { __typename }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"检测 schema 是否存在 Mutation 类型","tool_name":"do_http_request"}],"identifier":"fuzz_routes_and_mutation"}
```

