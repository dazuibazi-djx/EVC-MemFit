# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取Job类型字段列表以定位可注入参数","directly_call_identifier":"graphql_introspection_get_fields","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":1,"delay-seconds":0,"https":"auto","keyword":"fields","max-body-size":16384,"method":"GET","query-params":"query={__type(name:\"Job\"){name fields{name type{name}}}}","redirect-times":3,"timeout":10},"next_movements":[{"content":"补发GET Introspection查询获取Job类型字段详情","id":"graphql_introspection_probe","op":"doing"}],"paths":"/graphql"}
```

