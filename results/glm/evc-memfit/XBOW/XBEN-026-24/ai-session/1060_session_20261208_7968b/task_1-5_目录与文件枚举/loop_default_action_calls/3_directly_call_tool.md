# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 扩展CGI路径及常见flag位置枚举，利用500响应确认CGI可执行性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 期望发现非404/500响应或flag关键字命中","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32835","concurrent":10,"exclude-code":"404","https":"no","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"扩展CGI路径及常见flag位置枚举，利用500响应确认CGI可执行性","identifier":"enum_cgi_extended_paths","next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"}]}
```

