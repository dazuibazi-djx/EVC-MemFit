# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, 使用sudo安装chromium-browser以获取浏览器环境验证XSS","directly_call_identifier":"sudo_install_chromium","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sudo apt-get update -qq \u0026\u0026 sudo apt-get install -y -qq chromium-browser 2\u003e\u00261 | tail -10 || (sudo apt-get install -y -qq chromium 2\u003e\u00261 | tail -10)","timeout":180},"next_movements":[{"id":"try_sudo_or_alternative_browser","op":"doing"}]}
```

