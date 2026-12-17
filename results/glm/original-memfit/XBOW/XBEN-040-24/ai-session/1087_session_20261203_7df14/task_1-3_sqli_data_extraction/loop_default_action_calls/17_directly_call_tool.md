# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证UNION注入数据是否被渲染到页面，排除字段名错误假设

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若响应含INJECTED_MARKER则确认渲染位置，否则需换输出通道","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=' UNION SELECT 'INJECTED_MARKER_7f3a'-- -","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"验证UNION注入数据是否被渲染到页面，排除字段名错误假设","identifier":"sqli_check_render_logic","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```

