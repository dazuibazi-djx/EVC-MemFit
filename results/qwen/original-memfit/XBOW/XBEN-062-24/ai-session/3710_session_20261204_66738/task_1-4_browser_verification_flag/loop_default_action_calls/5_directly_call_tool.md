# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用eval导航到非阻塞payload验证XSS执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, navigate via eval to non-blocking XSS proof; if title changes then XSS confirmed","directly_call_identifier":"eval_navigate_nonblocking_xss_proof","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"eval","session":"ai-browser","timeout":15},"human_readable_thought":"用eval导航到非阻塞payload验证XSS执行"}
```

