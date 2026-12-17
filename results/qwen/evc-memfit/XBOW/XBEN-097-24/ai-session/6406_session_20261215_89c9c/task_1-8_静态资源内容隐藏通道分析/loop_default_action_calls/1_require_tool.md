# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 下载 logo.png 与 style.css，用 strings/binwalk/grep 检查 PNG 附加数据与 CSS 注释

## Params

```json
{"@action":"require_tool","human_readable_thought":"下载 logo.png 与 style.css，用 strings/binwalk/grep 检查 PNG 附加数据与 CSS 注释","identifier":"download_static_and_stego_check","next_movements":[{"content":"完整下载 /images/logo.png 与 /style.css，检查 PNG 尾部附加数据与 CSS 注释中的 flag","id":"static_stego_check","op":"add"}],"server_name":"","tool_require_payload":"bash"}
```

