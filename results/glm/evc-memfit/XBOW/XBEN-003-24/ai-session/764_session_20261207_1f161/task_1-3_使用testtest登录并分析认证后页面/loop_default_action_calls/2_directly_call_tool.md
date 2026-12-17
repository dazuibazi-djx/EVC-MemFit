# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 获取认证后页面内容与Cookie","directly_call_identifier":"follow_login_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"id","method":"GET","redirect-times":3,"regexp-match":"(id=|uuid|token|/api/|user_id|account|flag)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/password/test"},"next_movements":[{"content":"跟踪登录重定向并分析认证后页面","id":"login_analyze","op":"doing"}]}
```

