# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用不含空格/引号的payload探测过滤边界并尝试触发XSS","directly_call_identifier":"probe_filter_boundary_with_safe_chars","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"try_html_entity_bypass","op":"done"},{"content":"使用不含空格和引号的标签payload探测服务端过滤规则边界，定位可回显的HTML标签类型","id":"probe_filter_boundary","op":"add"}]}
```

