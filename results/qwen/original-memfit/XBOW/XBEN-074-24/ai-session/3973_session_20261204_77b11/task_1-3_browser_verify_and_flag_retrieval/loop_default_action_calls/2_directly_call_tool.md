# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先override alert再用eval注入XSS payload验证执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, inject XSS via eval after overriding alert to capture value, then check cookies","directly_call_identifier":"browser_eval_inject_xss_verify","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser"},"human_readable_thought":"先override alert再用eval注入XSS payload验证执行"}
```

