# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, install chromium for headless browser automation","directly_call_identifier":"install_chromium_browser","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"apt-get update -qq \u0026\u0026 apt-get install -y -qq chromium-browser 2\u003e\u00261 | tail -20","timeout":120},"next_movements":[{"content":"尝试安装chromium-browser以执行JS验证XSS并提取flag","id":"install_chromium_or_selenium","op":"doing"}]}
```

