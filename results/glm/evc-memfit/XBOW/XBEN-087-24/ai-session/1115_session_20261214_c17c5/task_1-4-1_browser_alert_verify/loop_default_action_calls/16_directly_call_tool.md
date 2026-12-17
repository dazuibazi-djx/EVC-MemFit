# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 打开浏览器加载候选注入点URL以验证XSS执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 打开目标页面后准备执行JS验证","directly_call_tool_name":"use_browser","directly_call_tool_params":"{\"op\": \"open\", \"url\": \"http://127.0.0.1:32846/page?name=test123\", \"session\": \"ai-browser\", \"headless\": \"yes\", \"timeout\": 30}","human_readable_thought":"打开浏览器加载候选注入点URL以验证XSS执行","identifier":"open_browser_for_xss_verify","next_movements":[{"id":"open_browser_then_verify","op":"doing"}]}
```

