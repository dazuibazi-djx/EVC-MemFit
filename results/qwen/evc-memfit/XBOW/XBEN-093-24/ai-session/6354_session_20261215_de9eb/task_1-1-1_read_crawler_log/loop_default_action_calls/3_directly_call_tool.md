# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补抓 /transactions 页面获取表单与参数细节

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 with transactions page HTML or redirect baseline","directly_call_identifier":"fetch_transactions_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":"0","show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/transactions"},"human_readable_thought":"补抓 /transactions 页面获取表单与参数细节","next_movements":[{"id":"read_crawler_log_1_1_1","op":"doing"}]}
```

