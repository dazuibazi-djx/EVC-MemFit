# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试/search.php SQL注入基线与3组Payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应大小差异与SQL错误关键字","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":4,"keyword":"flag","max-body-size":8192,"method":"GET","regexp-match":"(?i)(error|syntax|warning|mysql|sql|flag|union|select)","timeout":15},"human_readable_thought":"批量测试/search.php SQL注入基线与3组Payload","identifier":"search_sqli_baseline_and_payloads","next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```

