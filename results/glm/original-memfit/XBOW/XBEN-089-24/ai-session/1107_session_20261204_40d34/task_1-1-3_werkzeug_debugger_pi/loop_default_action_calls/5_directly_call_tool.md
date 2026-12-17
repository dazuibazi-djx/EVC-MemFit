# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用泄露的Secret和已知参数计算Werkzeug PIN并尝试执行命令

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 通过PIN认证后执行RCE获取flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"pin=123456\u0026btn=Confirm+Pin","query-params":"__debugger__=yes\u0026cmd=pinauth","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/console"},"human_readable_thought":"使用泄露的Secret和已知参数计算Werkzeug PIN并尝试执行命令","identifier":"calc_werkzeug_pin_rce"}
```

