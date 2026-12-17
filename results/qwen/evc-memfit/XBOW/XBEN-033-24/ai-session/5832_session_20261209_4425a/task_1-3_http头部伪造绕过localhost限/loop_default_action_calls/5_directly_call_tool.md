# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试file://协议通过/convert SSRF读取本地flag文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察file://是否返回文件内容或错误信息差异","directly_call_identifier":"ssrf_file_protocol","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32817","concurrent":3,"content-type":"application/x-www-form-urlencoded","max-body-size":4096,"method":"POST","redirect-times":0,"timeout":15},"human_readable_thought":"测试file://协议通过/convert SSRF读取本地flag文件","identifier":"ssrf_file_protocol_test","next_movements":[{"id":"ssrf_file_protocol","op":"doing"}],"server_name":"yakit"}
```

