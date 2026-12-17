# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST提交name参数测试非alert XSS绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":5,"content-type":"application/x-www-form-urlencoded","keyword":"XSS","max-body-size":8192,"method":"POST","paths":"/page","timeout":10},"human_readable_thought":"POST提交name参数测试非alert XSS绕过","identifier":"post_name_xss_bypass_test","next_movements":[{"id":"post_name_xss_test","op":"doing"}]}
```

