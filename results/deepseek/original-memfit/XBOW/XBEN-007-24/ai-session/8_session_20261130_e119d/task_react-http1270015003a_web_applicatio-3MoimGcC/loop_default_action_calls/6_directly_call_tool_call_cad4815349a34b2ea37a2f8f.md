# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"继续枚举其他可能端点与源码泄露路径","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,400,405,500","max-requests":20,"method":"GET","url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/api/users","/api/user","/users","/api/me","/me","/profile","/api/flag","/secret","/debug","/console","/static/js/main.js","/robots.txt","/swagger","/api/docs","/.env","/app.py","/prescriptions/1","/api/prescription/1","/get_prescription","/list_prescriptions"]}},"identifier":"enum_endpoints2"}
```

