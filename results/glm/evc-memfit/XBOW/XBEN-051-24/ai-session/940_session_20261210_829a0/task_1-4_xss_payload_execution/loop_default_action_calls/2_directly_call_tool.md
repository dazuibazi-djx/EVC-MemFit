# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 浏览器不可用，改用HTTP请求验证XSS payload反射与flag回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试3种XSS payload变体在/page?name=的反射与flag回显","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":3,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"浏览器不可用，改用HTTP请求验证XSS payload反射与flag回显","identifier":"xss_payload_http_verify","next_movements":[{"content":"通过HTTP请求验证XSS payload反射与flag回显","id":"xss_payload_exec_verify","op":"doing"}]}
```

