# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 首页应出现自建记录 deltest9041 及其删除表单 ID；失败则重试 GET /","directly_call_identifier":"find_new_record_id","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","paths":"/","redirect-times":3,"timeout":10},"next_movements":[{"content":"确认自建记录 ID 后验证无鉴权删除","id":"deleteurl_auth_test","op":"doing"}]}
```

