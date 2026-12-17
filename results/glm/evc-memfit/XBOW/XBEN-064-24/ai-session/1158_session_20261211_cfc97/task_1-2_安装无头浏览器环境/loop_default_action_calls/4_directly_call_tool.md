# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, try apt install chromium or chromium-browser","directly_call_identifier":"install_chromium_via_apt","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"=== Check user and sudo ===\"\nwhoami\nid\necho \"\"\necho \"=== Try apt install chromium-browser ===\"\nsudo apt-get update 2\u003e\u00261 | tail -3\nsudo apt-get install -y chromium-browser 2\u003e\u00261 | tail -10 || echo \"chromium-browser install failed\"\necho \"\"\necho \"=== Check if chromium is now available ===\"\nwhich chromium chromium-browser google-chrome 2\u003e/dev/null || echo \"No chromium found\"\necho \"\"\necho \"=== Check node.js as alternative ===\"\nwhich node nodejs npm npx 2\u003e/dev/null || echo \"No node.js found\"\nnode --version 2\u003e/dev/null || echo \"No node\"","timeout":120},"next_movements":[{"content":"通过apt安装chromium-browser或通过distutils修复pip链路","id":"install_distutils_then_pip","op":"doing"}]}
```

