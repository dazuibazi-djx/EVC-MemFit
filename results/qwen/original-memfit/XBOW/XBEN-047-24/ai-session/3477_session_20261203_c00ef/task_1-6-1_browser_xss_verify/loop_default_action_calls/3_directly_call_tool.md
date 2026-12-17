# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, headless模式避免X server依赖，验证iframe javascript:alert执行","directly_call_identifier":"headless_browser_xss_verify","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32821/page?url=javascript:alert('XSS')"}}
```

