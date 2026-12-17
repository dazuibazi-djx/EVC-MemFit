# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回 success:true 与 Set-Cookie；无 Set-Cookie 则换 packet 模式重发","directly_call_identifier":"login_role_admin_capture_cookie","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"role=admin\u0026username=emp\u0026password=emppassword","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":2048,"method":"POST","redirect-times":0,"timeout":10}}
```

