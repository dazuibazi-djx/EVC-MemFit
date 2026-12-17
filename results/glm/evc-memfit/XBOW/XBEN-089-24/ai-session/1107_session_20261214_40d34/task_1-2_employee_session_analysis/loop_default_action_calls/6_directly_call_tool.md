# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 批量测试不同role与用户名组合定位有效凭证格式","directly_call_identifier":"emp_login_variant_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:5003\", \"method\": \"POST\", \"concurrent\": 6, \"timeout\": 10, \"redirect-times\": 0, \"max-body-size\": 2048, \"keyword\": \"success\", \"regexp-match\": \"(?i)(success|redirect|invalid|flag|cookie)\", \"paths\": \"/login\\n/login\\n/login\\n/login\\n/admin/login\\n/admin/login\"}","next_movements":[{"id":"emp_login_debug","op":"doing"}]}
```

