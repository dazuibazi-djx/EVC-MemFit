# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取/logout泄露的app.py源码以分析login函数逻辑

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取完整源码用于凭证校验逻辑分析","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"login","method":"GET","regexp-match":"(?i)(def login|username|password|role|session|flag|secret)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/logout"},"human_readable_thought":"获取/logout泄露的app.py源码以分析login函数逻辑","identifier":"fetch_logout_source_code","next_movements":[{"id":"emp_login_source_code_analysis","op":"doing"}]}
```

