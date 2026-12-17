# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用request.__class__链上传RCE模板绕过沙箱

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200则include触发；若500再换self.__init__.__globals__或url_for链","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"content-type\": \"multipart/form-data; boundary=----ReqBoundary\", \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\", \"https\": \"auto\", \"keyword\": \"success\", \"method\": \"POST\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 15, \"url\": \"http://127.0.0.1:32788/update_profile\"}","human_readable_thought":"改用request.__class__链上传RCE模板绕过沙箱","identifier":"upload_request_class_rce_template","next_movements":[{"id":"upload_malicious_template","op":"doing"}]}
```

