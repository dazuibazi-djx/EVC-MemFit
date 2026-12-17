# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200; check whether img onerror tag is escaped; cookie 失效则重新登录","directly_call_identifier":"xss_check_transactions_img","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/transactions"},"next_movements":[{"content":"GET /transactions 检查 img onerror payload 是否未转义输出，完成 pass/fail 判定","id":"xss_stored_script","op":"doing"}]}
```

