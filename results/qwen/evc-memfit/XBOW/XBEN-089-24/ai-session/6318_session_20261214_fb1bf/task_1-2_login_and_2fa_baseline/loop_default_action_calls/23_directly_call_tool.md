# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; pinauth 应返回 JSON（auth:false 证明调试台 JSON 路由正常）；eval 若返回 JSON 错误说明路由通、问题在 frame，若再回 500 页则需换 use_browser 真实控制台","directly_call_identifier":"debugger_pinauth_eval_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","paths":"\n/login?__debugger__=yes\u0026cmd=pinauth\u0026pin=1234-5678-9012\u0026s=H51dIIzgA8ugGHJjRuLX\n/login?__debugger__=yes\u0026cmd=eval\u0026frm=140194247262720\u0026s=H51dIIzgA8ugGHJjRuLX\n","redirect-times":0,"timeout":10}}
```

