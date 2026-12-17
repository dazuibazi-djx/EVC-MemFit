# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, fallback to finish if no flag logic found","directly_call_identifier":"static_analysis_xss_flag_logic","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"try_firefox_headless_or_static_analysis","op":"done"},{"id":"try_python_headless_browser","op":"done"},{"id":"extract_flag_from_dom_cookie","op":"done"},{"id":"browser_open_xss_payload","op":"done"}]}
```

