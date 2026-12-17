# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若返回No Chrome错误则标记浏览器不可用并结束子任务","directly_call_identifier":"check_browser_availability","directly_call_tool_name":"use_browser","directly_call_tool_params":"{\"op\": \"open\", \"url\": \"http://127.0.0.1:32824/page\", \"session\": \"ai-browser\", \"headless\": \"yes\", \"timeout\": 10}","next_movements":[{"id":"verify_xss_flag","op":"doing"},{"id":"xss_injection_test","op":"doing"}]}
```

