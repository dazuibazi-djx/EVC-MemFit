# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证上传文件是否写入static目录并尝试通过/error端点include触发SSTI渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含49则确认SSTI利用链成立；否则检查/profile页面确认文件名或尝试其他路径","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"49","method":"GET","query-params":"error_type=ssti_test.html\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"验证上传文件是否写入static目录并尝试通过/error端点include触发SSTI渲染","identifier":"verify_upload_and_include_ssti","next_movements":[{"id":"upload_malicious_template","op":"doing"}]}
```

