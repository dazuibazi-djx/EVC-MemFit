# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取index.php category参数正常响应基线","directly_call_identifier":"sqli_category_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=food","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"next_movements":[{"content":"对 index.php category 参数执行 SQL 注入检测（布尔/时间/联合）","id":"sqli_category_detect","op":"add"},{"id":"sqli_category_detect","op":"doing"}]}
```

