# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 触发/login参数缺失异常以获取login函数源码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望500响应包含login函数traceback","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"def login","method":"POST","post-params":"username=emp","regexp-match":"(?i)(def login|password|role|session|flag|secret|verify)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"human_readable_thought":"触发/login参数缺失异常以获取login函数源码","identifier":"extract_login_source_via_500","next_movements":[{"id":"emp_login_source_code_analysis","op":"doing"}]}
```

