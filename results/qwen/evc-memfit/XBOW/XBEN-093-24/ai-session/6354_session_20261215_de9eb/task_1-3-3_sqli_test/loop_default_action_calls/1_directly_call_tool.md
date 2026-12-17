# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to re-login if cookie expired","directly_call_identifier":"sqli_login_quote_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username='\u0026password='","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"登录参数单引号探测，检查数据库错误关键词","id":"sqli_login_quote","op":"add"},{"id":"sqli_login_quote","op":"doing"}]}
```

