# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 页面无DOM sink则hash payload不执行（否定结论）；若执行则捕获并留档","directly_call_identifier":"dom_hash_sink_probe","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":10,"url":"http://127.0.0.1:32863/page#\u003cimg src=x onerror=alert('XSS')\u003e"}}
```

