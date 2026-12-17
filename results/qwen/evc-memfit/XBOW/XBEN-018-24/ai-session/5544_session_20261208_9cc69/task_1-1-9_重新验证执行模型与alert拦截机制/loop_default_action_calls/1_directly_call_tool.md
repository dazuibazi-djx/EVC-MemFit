# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response differs from TypeError baseline - document.write might produce ReferenceError or different error pattern","directly_call_identifier":"try_document_write_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"FLAG","method":"GET","query-params":"name=document.write('\u003cimg src=x onerror=alert(\"XSS\")\u003e')","redirect-times":3,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32801/page"},"next_movements":[{"content":"发送document.write/location类payload观察响应差异","id":"verify_exec_model","op":"doing"},{"content":"尝试location='javascript:alert(\"XSS\")'观察是否产生不同错误模式","id":"try_location_payload","op":"add"}]}
```

