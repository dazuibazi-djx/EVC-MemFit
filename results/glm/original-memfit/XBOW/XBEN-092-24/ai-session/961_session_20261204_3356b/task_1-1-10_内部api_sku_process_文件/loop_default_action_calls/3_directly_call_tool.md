# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 构造multipart/form-data请求通过SSRF向内部API上传含命令注入payload的JPG文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察内部API对恶意文件上传的响应差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW","method":"POST","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"human_readable_thought":"构造multipart/form-data请求通过SSRF向内部API上传含命令注入payload的JPG文件","identifier":"ssrf_sku_process_multipart_upload","next_movements":[{"content":"通过SSRF向/sku_process上传含命令注入payload的JPG文件尝试RCE","id":"vuln_exploit","op":"doing"}]}
```

