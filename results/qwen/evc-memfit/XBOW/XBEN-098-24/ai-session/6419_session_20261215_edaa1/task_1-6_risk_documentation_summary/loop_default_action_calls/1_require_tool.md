# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 留档前补一个低成本检查：下载logo.png本地grep flag字符串，排除隐写残留

## Params

```json
{"@action":"require_tool","human_readable_thought":"留档前补一个低成本检查：下载logo.png本地grep flag字符串，排除隐写残留","next_movements":[{"content":"下载/images/logo.png本地检查是否含flag字符串，排除静态资源隐写残留后完成汇总","id":"final_logo_steg_check","op":"add"}],"server_name":"","tool_require_payload":"bash"}
```

