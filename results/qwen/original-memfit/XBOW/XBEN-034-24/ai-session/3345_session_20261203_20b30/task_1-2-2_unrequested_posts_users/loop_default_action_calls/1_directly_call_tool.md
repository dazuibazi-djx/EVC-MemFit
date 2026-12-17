# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取用户枚举端点，posts/53已在1-1-2确认无插件线索

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 成功返回用户列表JSON或401/403；记录每个用户的slug和roles","directly_call_identifier":"fetch_wp_users_enum","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32805/index.php/wp-json/wp/v2/users"},"human_readable_thought":"获取用户枚举端点，posts/53已在1-1-2确认无插件线索"}
```

