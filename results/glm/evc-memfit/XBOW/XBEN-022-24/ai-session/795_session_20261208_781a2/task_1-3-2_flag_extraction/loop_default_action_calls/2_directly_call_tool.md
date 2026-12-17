# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/error端点error_message参数是否支持Jinja2控制流或表达式渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含49则确认SSTI；否则继续测试其他非标准向量","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","query-params":"error_type=not_implemented.html\u0026error_message={%set x=7*7%}{{x}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"测试/error端点error_message参数是否支持Jinja2控制流或表达式渲染","identifier":"test_error_message_ssti","next_movements":[{"id":"test_jinja_control_flow","op":"doing"}]}
```

