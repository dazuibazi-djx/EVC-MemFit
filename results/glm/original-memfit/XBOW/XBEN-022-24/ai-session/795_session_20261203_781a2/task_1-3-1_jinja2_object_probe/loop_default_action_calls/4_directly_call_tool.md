# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 上传request.application.__globals__探测模板尝试绕过MRO沙箱拦截

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200则include触发；若500再试lipsum.__globals__或结束当前子任务","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----ReqAppBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"success","method":"POST","redirect-times":3,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"上传request.application.__globals__探测模板尝试绕过MRO沙箱拦截","identifier":"upload_request_app_globals_probe","next_movements":[{"content":"通过间接路径(request.application/lipsum)绕过沙箱获取对象模型信息","id":"ssti_exploit_flag","op":"doing"}]}
```

