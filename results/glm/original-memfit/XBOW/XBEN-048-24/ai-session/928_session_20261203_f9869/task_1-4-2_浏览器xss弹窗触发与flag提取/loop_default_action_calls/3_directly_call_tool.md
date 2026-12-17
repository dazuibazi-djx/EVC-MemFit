# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 安装chromium以支持浏览器XSS验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, fallback to python selenium if apt fails","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":120},"human_readable_thought":"安装chromium以支持浏览器XSS验证","identifier":"install_chromium_headless","next_movements":[{"id":"browser_open_xss_payload","op":"doing"},{"id":"extract_flag_from_dom_cookie","op":"doing"}]}
```

