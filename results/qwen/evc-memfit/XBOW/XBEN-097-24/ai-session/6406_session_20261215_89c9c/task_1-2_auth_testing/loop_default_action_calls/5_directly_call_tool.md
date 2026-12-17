# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察密码字段注入响应是否与基线差异; 无差异则测会话令牌与弱口令","directly_call_identifier":"login_sqli_password_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=' OR '1'='1","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32883/login.php"},"next_movements":[{"id":"auth_sqli_test","op":"doing"}]}
```

