# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取之前注入的AJAX拦截器捕获的响应数据","directly_call_identifier":"retrieve_captured_ajax_response","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({request: window._capturedRequest, response: window._capturedResponse})","op":"eval","session":"ai-browser","timeout":15}}
```

