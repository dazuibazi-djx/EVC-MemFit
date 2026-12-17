# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取上传页面HTML以分析表单字段与CSRF token","directly_call_identifier":"probe_upload_form_structure","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"form","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/posts/upload-article.php"},"next_movements":[{"content":"探测上传接口表单结构与字段","id":"upload_form_recon","op":"add"},{"content":"尝试上传含恶意PHP代码的文件","id":"upload_malicious_php","op":"add"},{"content":"通过LFI入口包含已上传文件验证执行","id":"lfi_include_uploaded","op":"add"}]}
```

