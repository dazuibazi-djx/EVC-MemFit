# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探密码参数注入XSS存活。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or redirect, check for script injection in response body","directly_call_identifier":"fuzz_xss_password_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=%22%3E%3Cscript%3Ealert(1)%3C/script%3E","show-request":"yes","url":"http://127.0.0.1:32786/"},"human_readable_thought":"探密码参数注入XSS存活。","identifier":"xss_probe_login_password_param","server_name":""}
```

