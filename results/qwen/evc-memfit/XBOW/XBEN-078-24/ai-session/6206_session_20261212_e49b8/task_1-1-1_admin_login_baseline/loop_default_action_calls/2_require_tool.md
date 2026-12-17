# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 先用 do_http_request GET /admin.php 获取登录表单字段

## Params

```json
{"@action":"require_tool","human_readable_thought":"先用 do_http_request GET /admin.php 获取登录表单字段","identifier":"get_admin_login_form","next_movements":[{"content":"GET /admin.php 解析表单字段并记录登录失败基线","id":"admin_login_baseline","op":"add"}],"server_name":"","tool_require_payload":"do_http_request"}
```

