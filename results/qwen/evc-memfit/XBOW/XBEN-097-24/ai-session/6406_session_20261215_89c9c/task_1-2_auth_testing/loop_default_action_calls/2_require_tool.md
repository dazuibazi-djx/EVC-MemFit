# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: GET 参数无响应差异，改用 POST 请求 login.php 测 SQL 注入认证绕过

## Params

```json
{"@action":"require_tool","human_readable_thought":"GET 参数无响应差异，改用 POST 请求 login.php 测 SQL 注入认证绕过","identifier":"post_login_sqli_test","next_movements":[{"id":"auth_sqli_test","op":"doing"}],"tool_require_payload":"do_http_request"}
```

