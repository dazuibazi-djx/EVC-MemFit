# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 OK with HTML body","directly_call_identifier":"root_path_structure_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"script","method":"GET","regexp-match":"(?i)(\u003cscript|on\\w+=|javascript:|\u003cform|\u003cinput|\\.js|\\.css)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32828/"},"next_movements":[{"content":"检查根路径响应体结构与隐藏输入点","id":"root_path_structure_check","op":"doing"}]}
```

