# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举常见处方/管理端点，观察未授权时的响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,302,400,401,403,500","max-requests":10,"method":"GET","url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/add_prescription","/prescriptions","/view_prescriptions","/view","/prescription","/api/prescriptions","/logout","/dashboard","/flag","/admin"]}},"identifier":"enum_endpoints"}
```

