# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测哪些路径是真实路由（405 可见端点列表）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,400,405,500","max-requests":15,"method":"GET","url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/login","/logout","/add_prescription","/view_prescriptions","/prescription","/api/session","/user","/index","/api/prescriptions/all","/prescriptions/list","/api/view","/api/get","/api/data","/db","/database"]}},"identifier":"method_probe"}
```

