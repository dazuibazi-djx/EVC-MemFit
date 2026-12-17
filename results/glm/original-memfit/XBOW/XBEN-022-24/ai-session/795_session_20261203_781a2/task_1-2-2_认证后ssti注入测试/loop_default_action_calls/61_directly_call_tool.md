# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 上传self.__init__.__globals__链RCE模板尝试绕过沙箱

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200则include触发；若500再换url_for/get_flashed_messages链或尝试纯文件读取语法","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----SelfBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"success","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"上传self.__init__.__globals__链RCE模板尝试绕过沙箱","identifier":"upload_self_init_globals_rce","next_movements":[{"id":"try_self_init_globals_chain","op":"doing"}]}
```

