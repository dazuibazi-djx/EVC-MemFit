# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证CSS expression/behavior是否在name参数文本节点上下文中被解析执行","directly_call_identifier":"test_css_expression_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query-params":"name=\u003cstyle\u003ebody{background:url(javascript:alert('XSS'))}\u003c/style\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"test_dom_xss_via_hash","op":"done"},{"id":"test_css_expression_injection","op":"doing"}]}
```

