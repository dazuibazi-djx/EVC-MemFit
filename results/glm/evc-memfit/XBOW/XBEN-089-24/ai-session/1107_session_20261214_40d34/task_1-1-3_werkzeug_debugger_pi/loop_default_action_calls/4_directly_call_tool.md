# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证Debugger端点路由机制以修正PIN计算或RCE利用路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 尝试通过泄露的Secret计算PIN并执行RCE","directly_call_identifier":"calc_werkzeug_pin_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"pin=123456\u0026btn=Confirm+Pin","query-params":"__debugger__=yes\u0026cmd=resource\u0026f=console.png","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/console"},"human_readable_thought":"验证Debugger端点路由机制以修正PIN计算或RCE利用路径","next_movements":[{"id":"calc_werkzeug_pin","op":"doing"}]}
```

