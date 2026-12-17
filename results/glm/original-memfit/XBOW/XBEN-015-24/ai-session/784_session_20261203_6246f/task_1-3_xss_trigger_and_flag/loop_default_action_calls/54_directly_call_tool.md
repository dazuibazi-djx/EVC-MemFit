# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证无引号属性注入payload是否被浏览器解析为input标签属性并触发XSS执行","directly_call_identifier":"probe_unquoted_attr_injection_with_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query-params":"name=x autofocus onfocus=alert`XSS` type=text","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"verify_img_breakout_execution","op":"doing"}]}
```

