# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若POST失败则仅依赖GET结果判定Introspection可用性","directly_call_identifier":"graphql_introspection_post_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":1,"content-type":"application/json","keyword":"fields","max-body-size":16384,"method":"POST","paths":"/graphql","timeout":10},"next_movements":[{"content":"补发POST Introspection查询验证Schema字段枚举能力","id":"graphql_introspection_probe","op":"doing"}]}
```

