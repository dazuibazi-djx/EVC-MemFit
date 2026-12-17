# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 编写自动化盲注脚本提取admin密码

## Params

```json
{"@action":"require_tool","human_readable_thought":"编写自动化盲注脚本提取admin密码","identifier":"blind_sqli_script","next_movements":[{"content":"编写Python自动化盲注脚本提取admin密码hash","id":"write_blind_script","op":"add"},{"content":"执行盲注脚本提取完整密码","id":"run_blind_extract","op":"add"},{"content":"用提取的密码登录验证","id":"login_with_hash","op":"add"}],"tool_require_payload":"bash"}
```

