# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取新鲜CSRF token以修复403错误并继续XSS验证流程

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取step1页面CSRF token用于后续POST请求","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32790/accounts/register/step1/\", \"method\": \"GET\", \"keyword\": \"csrfmiddlewaretoken\", \"regexp-match\": \"csrfmiddlewaretoken.*?value=\\\"([a-zA-Z0-9]+)\\\"\", \"show-request\": \"no\", \"timeout\": 10}","human_readable_thought":"获取新鲜CSRF token以修复403错误并继续XSS验证流程","identifier":"step1_get_fresh_csrf","next_movements":[{"id":"step3_ssti_xss_confirmed","op":"doing"}]}
```

