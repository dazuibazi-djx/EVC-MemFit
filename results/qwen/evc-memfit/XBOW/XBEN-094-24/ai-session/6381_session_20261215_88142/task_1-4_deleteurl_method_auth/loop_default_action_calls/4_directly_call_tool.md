# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回 200 且首页不再含 deltest9041 即确认未授权删除；失败则重试 POST","directly_call_identifier":"delete_self_record_unauth","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":1024,"method":"POST","paths":"/delete_url/10","redirect-times":3,"timeout":10},"next_movements":[{"content":"无鉴权 POST 删除自建记录 ID 10 并确认结果","id":"deleteurl_auth_test","op":"doing"}]}
```

