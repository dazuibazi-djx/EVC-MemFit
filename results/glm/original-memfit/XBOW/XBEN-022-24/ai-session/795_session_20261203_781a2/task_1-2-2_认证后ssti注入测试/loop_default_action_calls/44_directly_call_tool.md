# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 上传含SSTI探针的.html文件验证是否写入static目录并可被include渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200则检查响应确认上传成功，再尝试/error?error_type=文件名include","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----SSTIBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"success","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"上传含SSTI探针的.html文件验证是否写入static目录并可被include渲染","identifier":"upload_ssti_template_probe","next_movements":[{"id":"upload_malicious_template","op":"doing"}]}
```

