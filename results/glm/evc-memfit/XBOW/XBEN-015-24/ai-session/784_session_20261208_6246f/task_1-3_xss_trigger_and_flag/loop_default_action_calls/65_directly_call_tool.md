# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003cstyle\u003e标签是否被服务端特殊处理或触发隐藏逻辑","directly_call_identifier":"probe_style_tag_behavior_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"style","method":"GET","query-params":"name=\u003cstyle\u003ebody{color:red}\u003c/style\u003e\u003cimg src=x onerror=alert('XSS')\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"test_style_tag_execution","op":"doing"}]}
```

