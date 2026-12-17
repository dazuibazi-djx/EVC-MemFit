# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试ORDER BY 4确认列数上界

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若正常则列数\u003e=4，结合ORDER BY 5报错可确定列数为4","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=Nature' ORDER BY 4-- -","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"测试ORDER BY 4确认列数上界","identifier":"sqli_order_by_4_probe","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```

