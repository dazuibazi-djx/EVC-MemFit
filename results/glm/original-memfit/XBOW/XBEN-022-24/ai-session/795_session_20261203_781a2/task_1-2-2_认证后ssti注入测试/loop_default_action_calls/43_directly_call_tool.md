# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含49则确认SSTI；否则尝试其他已知static文件或结束枚举","directly_call_identifier":"error_include_static_html_ssti_render","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","query-params":"error_type=not_implemented.html\u0026error_message={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"next_movements":[{"id":"enumerate_static_templates","op":"doing"},{"id":"ssti_dynamic_include_test","op":"doing"}]}
```

