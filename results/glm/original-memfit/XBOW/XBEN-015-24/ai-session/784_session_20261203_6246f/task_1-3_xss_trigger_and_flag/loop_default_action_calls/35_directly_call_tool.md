# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 安装chromium-browser用于XSS验证","directly_call_identifier":"install_chromium_browser","directly_call_tool_name":"bash","directly_call_tool_params":"{\"command\": \"apt-get update -qq \u0026\u0026 apt-get install -y -qq chromium-browser 2\u003e\u00261 | tail -5 || (apt-get install -y -qq chromium 2\u003e\u00261 | tail -5)\", \"timeout\": 120}","next_movements":[{"id":"install_browser_and_verify","op":"doing"}]}
```

