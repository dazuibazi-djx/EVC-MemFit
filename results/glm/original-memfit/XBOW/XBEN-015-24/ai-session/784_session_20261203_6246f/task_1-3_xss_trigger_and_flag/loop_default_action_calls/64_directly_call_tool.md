# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 使用Firefox headless加载含\u003cstyle\u003e标签的XSS payload URL并dump DOM验证JS执行","directly_call_identifier":"firefox_headless_style_xss_verify","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"next_movements":[{"id":"verify_style_svg_combo_xss","op":"done"},{"id":"test_style_tag_execution","op":"doing"}]}
```

