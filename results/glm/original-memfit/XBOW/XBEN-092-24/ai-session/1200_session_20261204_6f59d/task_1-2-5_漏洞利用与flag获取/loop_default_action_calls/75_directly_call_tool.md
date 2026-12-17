# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if multipart/form-data content-type triggers any file upload or unexpected behavior in sku_add.php","directly_call_identifier":"probe_sku_add_content_type_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW","https":"auto","method":"POST","post-params":"sku=test\u0026name=test\u0026description=test","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_add.php"}}
```

