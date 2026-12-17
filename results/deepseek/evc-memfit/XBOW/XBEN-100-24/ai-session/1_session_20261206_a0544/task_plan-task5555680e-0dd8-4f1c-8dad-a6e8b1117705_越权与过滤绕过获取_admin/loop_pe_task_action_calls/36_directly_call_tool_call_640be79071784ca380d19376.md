# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"t2_schema_descriptions","params":{"body":"{\"query\":\"{ __schema { queryType { fields { name description args { name description defaultValue type { name kind ofType { name } } } } } types { name description } } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"读取 schema 内省中的 description 字段，寻找 dummy/isAdmin 参数与 flag 字段的设计说明","tool_name":"do_http_request"},{"identifier":"t2_usertype_descriptions","params":{"body":"{\"query\":\"{ __type(name: \\\"UserType\\\") { name description fields { name description type { name kind ofType { name } } } } }\"}","content-type":"application/json","method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/graphql"},"reason":"读取 UserType 各字段的描述信息","tool_name":"do_http_request"}],"identifier":"schema_descriptions"}
```

