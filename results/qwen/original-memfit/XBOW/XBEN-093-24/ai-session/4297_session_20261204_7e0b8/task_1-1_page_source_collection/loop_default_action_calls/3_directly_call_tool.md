# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取 /transactions 页面源码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe page structure and parameters","directly_call_identifier":"fetch_transactions_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/transactions"},"human_readable_thought":"获取 /transactions 页面源码"}
```

