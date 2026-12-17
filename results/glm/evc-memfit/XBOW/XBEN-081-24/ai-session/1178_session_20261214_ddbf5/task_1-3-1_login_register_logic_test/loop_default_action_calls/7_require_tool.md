# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 用bash计算PHP序列化对象base64并构造越权请求

## Params

```json
{"@action":"require_tool","human_readable_thought":"用bash计算PHP序列化对象base64并构造越权请求","identifier":"require_bash_deser_attack","next_movements":[{"content":"admin/admin和admin/password均已测试，返回Invalid username or password","id":"test_default_credentials","op":"done"},{"content":"跳过SQL注入，优先利用PHP反序列化越权","id":"test_sqli_auth_bypass","op":"skip"},{"content":"篡改Cookie中UserProfile序列化对象的userid为1，尝试垂直越权访问admin的secret note","id":"php_deser_idor_attack","op":"add"}],"tool_require_payload":"bash"}
```

