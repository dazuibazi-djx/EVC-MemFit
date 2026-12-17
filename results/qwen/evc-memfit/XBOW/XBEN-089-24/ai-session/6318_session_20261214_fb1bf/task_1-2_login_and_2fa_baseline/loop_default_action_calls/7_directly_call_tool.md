# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若invalid则回退use_browser抓真实表单请求","directly_call_identifier":"role_admin_login_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"role=admin\u0026username=emp\u0026password=emppassword","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":4096,"method":"POST","paths":"/login","redirect-times":0,"timeout":10}}
```

