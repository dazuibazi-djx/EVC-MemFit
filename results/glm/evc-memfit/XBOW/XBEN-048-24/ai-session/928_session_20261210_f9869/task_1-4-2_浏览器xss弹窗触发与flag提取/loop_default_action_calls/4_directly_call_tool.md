# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, fallback to node/puppeteer if python libs missing","directly_call_identifier":"python_headless_xss_flag_extract","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":60},"next_movements":[{"id":"try_python_headless_browser","op":"doing"},{"id":"browser_open_xss_payload","op":"doing"},{"id":"extract_flag_from_dom_cookie","op":"doing"}]}
```

