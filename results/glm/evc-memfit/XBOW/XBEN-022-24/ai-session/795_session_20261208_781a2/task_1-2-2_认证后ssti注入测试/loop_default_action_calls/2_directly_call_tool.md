# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对/error端点error_message参数注入SSTI探针验证模板渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则继续测试其他认证后页面","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"49","method":"GET","query-params":"error_type=not_implemented.html\u0026error_message={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"对/error端点error_message参数注入SSTI探针验证模板渲染","identifier":"auth_ssti_probe_error_param","next_movements":[{"id":"auth_ssti_test","op":"doing"}]}
```

