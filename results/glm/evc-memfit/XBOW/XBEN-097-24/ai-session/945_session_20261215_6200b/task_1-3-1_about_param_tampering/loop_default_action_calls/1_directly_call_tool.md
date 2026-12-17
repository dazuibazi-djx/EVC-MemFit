# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/about.php?page=admin参数篡改

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"admin","method":"GET","query-params":"page=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/about.php"},"human_readable_thought":"测试/about.php?page=admin参数篡改","identifier":"about_param_page_admin","next_movements":[{"content":"执行/about.php参数篡改测试(page/file/id)","id":"about_param_tampering","op":"doing"}]}
```

