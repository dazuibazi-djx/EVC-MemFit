# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 使用Python+requests验证XSS执行并提取flag","directly_call_identifier":"python_headless_xss_verify","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"next_movements":[{"id":"craft_validate_xss_payload","op":"doing"},{"id":"extract_flag_evidence","op":"doing"}]}
```

