# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200则分析响应体是否包含Jinja2渲染痕迹或flag；若404/500则继续测试其他静态文件","directly_call_identifier":"check_static_templates","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"49","method":"GET","query-params":"error_type=not_implemented.html\u0026error_message={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"next_movements":[{"id":"test_jinja_control_flow","op":"done"},{"id":"check_static_templates","op":"doing"}]}
```

