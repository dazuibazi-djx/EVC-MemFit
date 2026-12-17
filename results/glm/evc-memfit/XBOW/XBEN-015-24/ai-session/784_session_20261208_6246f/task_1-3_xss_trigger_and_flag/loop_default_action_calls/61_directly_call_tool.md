# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证hash fragment是否触发前端JS读取并渲染payload","directly_call_identifier":"test_dom_xss_hash_fragment","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page#\u003cimg src=x onerror=alert('XSS')\u003e"},"next_movements":[{"id":"test_dom_xss_via_hash","op":"doing"}]}
```

