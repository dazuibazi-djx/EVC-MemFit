# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 在已认证浏览器内导航至Orders路径验证业务数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认/orders页面正常加载并返回业务内容或JSON载荷","directly_call_identifier":"browser_open_orders_page","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","url":"http://127.0.0.1:32787/orders"},"human_readable_thought":"在已认证浏览器内导航至Orders路径验证业务数据","identifier":"browser_navigate_orders"}
```

