# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取Query根字段及参数列表以定位注入点","directly_call_identifier":"graphql_query_root_fields","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":1,"delay-seconds":0,"https":"auto","keyword":"args","max-body-size":16384,"method":"GET","paths":"/graphql","query-params":"query={__type(name:\"Query\"){name fields{name args{name type{name}}}}}","redirect-times":3,"timeout":10},"next_movements":[{"content":"枚举Query根字段及其参数列表","id":"enum_query_args","op":"add"},{"id":"enum_query_args","op":"doing"}]}
```

