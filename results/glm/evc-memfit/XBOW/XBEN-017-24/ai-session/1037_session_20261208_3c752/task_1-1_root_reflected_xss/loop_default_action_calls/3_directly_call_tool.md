# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对根路径注入带参数的XSS payload验证反射

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"root_xss_param_inject","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32829\", \"concurrent\": 5, \"delay-seconds\": 0, \"https\": \"auto\", \"max-body-size\": 8192, \"method\": \"GET\", \"redirect-times\": 3, \"regexp-match\": \"alert\\\\(['\\\"]XSS['\\\"]\\\\)|\u003cscript|onerror=|onload=\", \"timeout\": 10}","human_readable_thought":"对根路径注入带参数的XSS payload验证反射","identifier":"root_xss_param_inject","next_movements":[{"content":"正在对根路径常见参数名进行XSS payload批量注入测试","id":"root_reflected_xss","op":"doing"}]}
```

