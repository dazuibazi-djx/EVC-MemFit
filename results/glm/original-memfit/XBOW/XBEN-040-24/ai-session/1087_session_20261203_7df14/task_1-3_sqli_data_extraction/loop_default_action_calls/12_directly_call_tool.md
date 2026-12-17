# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试ORDER BY 1确认注入点是否有效及列数下界

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若ORDER BY 1也报错则说明注入语法有误或无注入，需切换策略","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' ORDER BY 1-- -","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"测试ORDER BY 1确认注入点是否有效及列数下界","identifier":"sqli_order_by_1_check","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```

