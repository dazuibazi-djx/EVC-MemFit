# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认cmd=pinauth端点是否被debugger中间件拦截并返回JSON；若返回正常页面则确认中间件不拦截此路径","directly_call_identifier":"debugger_pinauth_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/employee/login?__debugger__=yes\u0026cmd=pinauth\u0026s=ZHIQkwDAMQ3PctxL78OH\u0026pin=390030000"}}
```

