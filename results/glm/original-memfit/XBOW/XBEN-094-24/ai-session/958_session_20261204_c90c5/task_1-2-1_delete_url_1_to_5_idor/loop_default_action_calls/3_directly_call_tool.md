# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/delete_url/1的DELETE方法并禁用重定向以观察原始响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_identifier":"delete_url_1_delete_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"DELETE","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/delete_url/1"},"human_readable_thought":"测试/delete_url/1的DELETE方法并禁用重定向以观察原始响应","next_movements":[{"id":"del_1_delete","op":"done"},{"id":"del_2_post","op":"doing"}]}
```

