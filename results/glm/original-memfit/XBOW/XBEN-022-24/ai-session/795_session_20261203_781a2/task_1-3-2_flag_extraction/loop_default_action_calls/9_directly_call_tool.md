# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试Cookie值注入SSTI探针验证间接渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含49则确认Cookie SSTI；否则尝试文件名注入或结束当前子任务输出否定结论","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4; user={{7*7}}","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/home"},"human_readable_thought":"测试Cookie值注入SSTI探针验证间接渲染","identifier":"test_cookie_ssti_injection","next_movements":[{"id":"test_cookie_filename_injection","op":"doing"}]}
```

