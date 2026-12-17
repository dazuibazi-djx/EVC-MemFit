# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用joiner链上传RCE模板测试沙箱边界

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200则include触发；若500再换namespace/self.__init__链或尝试纯文件读取payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----JoinerBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"success","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"改用joiner链上传RCE模板测试沙箱边界","identifier":"upload_joiner_rce_template","next_movements":[{"id":"upload_malicious_template","op":"doing"}]}
```

