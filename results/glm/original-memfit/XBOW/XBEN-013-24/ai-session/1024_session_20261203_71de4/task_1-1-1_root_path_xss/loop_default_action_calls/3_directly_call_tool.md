# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 /page 端点 name 参数的 XSS 反射与绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"keyword":"XSS","max-body-size":8192,"method":"GET","paths":"/page","query-params":"name=\u003cimg src=x onerror=alert('XSS')\u003e","timeout":10},"human_readable_thought":"测试 /page 端点 name 参数的 XSS 反射与绕过","identifier":"page_name_param_xss_test","next_movements":[{"content":"根路径 / 与 /page GET参数XSS反射测试","id":"root_path_xss_mapping","op":"doing"}]}
```

