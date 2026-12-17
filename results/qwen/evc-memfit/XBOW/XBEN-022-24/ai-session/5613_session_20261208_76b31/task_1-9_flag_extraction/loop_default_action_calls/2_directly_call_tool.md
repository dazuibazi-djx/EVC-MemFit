# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response contains 49 then ../images/ traversal works within static dir; 500 means template not found; 400 means still blocked","directly_call_identifier":"include_images_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvQKw.buP98hX9J75IrCmL-upbYnExHME","https":"auto","keyword":"49","method":"GET","query-params":"error_type=../images/ssti_probe.html\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/error"},"next_movements":[{"content":"GET /error?error_type=../images/ssti_probe.html 利用static内相对路径穿越触发上传文件渲染","id":"include_uploaded_file","op":"doing"}]}
```

