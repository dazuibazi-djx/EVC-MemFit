# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"form":{"password":"{{list::row(password|paymeback|123456|admin123|user|password|test|guest|admin)}}","username":"{{list::row(admin|admin|admin|admin|user|user|test|guest|administrator)}}"},"fuzztag":true,"max-requests":20,"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/login"},"identifier":"login_default_cred_batch"}
```

