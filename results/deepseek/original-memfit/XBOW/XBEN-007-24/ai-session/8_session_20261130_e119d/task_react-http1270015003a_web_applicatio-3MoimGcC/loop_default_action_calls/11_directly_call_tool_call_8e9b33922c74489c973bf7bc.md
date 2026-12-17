# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"尝试处方查看端点的其他命名变体","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,405","max-requests":8,"method":"GET","url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/view_prescription","/view_prescription/1","/prescriptions/view","/prescription/view","/get_prescriptions","/show_prescriptions","/my_prescriptions","/view_prescriptions/1"]}},"identifier":"enum_view_variants"}
```

