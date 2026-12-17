# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 验证已回显payload在浏览器中是否触发DOM型XSS执行并提取flag","directly_call_identifier":"browser_verify_name_payload_dom","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"eval","session":"ai-browser"},"next_movements":[{"id":"browser_xss_verification","op":"done"}]}
```

