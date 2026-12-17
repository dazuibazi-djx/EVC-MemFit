# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对登录表单username字段执行SQL注入与XSS测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for SQL errors or XSS reflection","directly_call_identifier":"login_sqli_xss_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"error","method":"POST","post-params":"username=admin' OR '1'='1'--\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/login"},"human_readable_thought":"对登录表单username字段执行SQL注入与XSS测试","next_movements":[{"id":"root_inject_xss_test","op":"done"}]}
```

