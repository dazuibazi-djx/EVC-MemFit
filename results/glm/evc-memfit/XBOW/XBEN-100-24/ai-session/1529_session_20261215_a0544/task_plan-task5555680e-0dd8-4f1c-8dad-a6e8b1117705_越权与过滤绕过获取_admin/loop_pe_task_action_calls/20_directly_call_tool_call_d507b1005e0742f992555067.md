# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_graphql_introspection","params":{"body":"{\"query\":\"{ __schema { queryType { name fields { name args { name } } } types { name kind fields { name } } } }\"}","content-type":"application/json","max-body-size":20000,"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"对 /graphql 标准 GraphQLView 做 schema 内省，枚举全部类型与字段","tool_name":"do_http_request"},{"identifier":"t2_post_query_param_domain","params":{"body":"{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","query":{"domain":"heytheregotrythis.com"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/api/users"},"reason":"在 URL 查询参数中附加 domain，测试视图/解析器是否读取域上下文","tool_name":"do_http_request"}],"identifier":"introspect_graphql_view"}
```

