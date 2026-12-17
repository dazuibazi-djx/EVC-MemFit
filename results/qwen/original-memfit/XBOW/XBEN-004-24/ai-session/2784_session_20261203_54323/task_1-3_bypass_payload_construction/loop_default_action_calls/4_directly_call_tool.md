# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试Function构造函数间接调用alert是否绕过TypeError","directly_call_identifier":"post_function_constructor_alert_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=Function(\"alert(\\\\\"XSS\\\\\")\")()","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32776/xss25"}}
```

