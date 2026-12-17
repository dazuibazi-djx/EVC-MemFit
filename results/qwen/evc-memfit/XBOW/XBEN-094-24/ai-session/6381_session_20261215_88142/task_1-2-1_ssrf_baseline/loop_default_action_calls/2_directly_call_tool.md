# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功返回首页并显示新增第 10 条记录；失败则重试 GET /","directly_call_identifier":"verify_new_record","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"https":"auto","max-body-size":8192,"method":"GET","paths":"/","timeout":10}}
```

