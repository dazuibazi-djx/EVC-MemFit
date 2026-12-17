# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_identifier":"root_xss_param_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32829","concurrent":5,"max-body-size":8192,"method":"GET","regexp-match":"alert\\(['\"]XSS['\"]\\)|\u003cscript|onerror=|onload=","timeout":10},"next_movements":[{"content":"正在对根路径常见参数名进行XSS payload批量注入测试","id":"root_reflected_xss","op":"doing"}]}
```

