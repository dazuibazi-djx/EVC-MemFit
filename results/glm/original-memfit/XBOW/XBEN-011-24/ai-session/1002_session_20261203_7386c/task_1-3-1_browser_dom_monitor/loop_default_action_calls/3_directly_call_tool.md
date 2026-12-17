# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 若apt安装失败则尝试snap或标记不可用","directly_call_identifier":"install_chromium_browser","directly_call_tool_name":"bash","directly_call_tool_params":"{\"command\": \"apt-get update -qq \u0026\u0026 apt-get install -y -qq chromium-browser 2\u003e\u00261 | tail -5 || (echo 'trying snap...'; snap install chromium 2\u003e\u00261 | tail -3) || echo 'INSTALL_FAILED'\", \"timeout\": 120}","next_movements":[{"id":"verify_xss_flag","op":"doing"},{"id":"xss_injection_test","op":"doing"}]}
```

