# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请单次HTTP请求工具，逐组合测试登录凭据

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请单次HTTP请求工具，逐组合测试登录凭据","identifier":"request_login_http_tool","next_movements":[{"content":"对 /login 依次提交 test:test、admin/admin、admin/password、admin/123456 登录请求并记录响应","id":"weak_cred_login_test","op":"add"}],"server_name":"","tool_require_payload":"do_http_request"}
```

