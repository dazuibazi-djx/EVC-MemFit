# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用batch测试数字ID作为username路径参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试数字ID作为/password/{username}路径参数是否匹配用户","directly_call_identifier":"idor_numeric_id_path_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32797","concurrent":5,"keyword":"user_id","redirect-times":0,"timeout":10},"human_readable_thought":"用batch测试数字ID作为username路径参数","next_movements":[{"id":"numeric_id_fuzz","op":"doing"}]}
```

