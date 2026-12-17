# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 上传含RCE payload的模板文件并通过/error端点include触发执行读取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200且含flag则完成；若500则尝试其他RCE链或文件读取payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----RCEBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"flag","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"上传含RCE payload的模板文件并通过/error端点include触发执行读取flag","identifier":"upload_rce_template_include","next_movements":[{"id":"upload_malicious_template","op":"doing"}]}
```

