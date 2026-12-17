# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 完成最后一个/root/flag路径的单重编码穿越测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望200+flag内容或400/403/404确认无效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"完成最后一个/root/flag路径的单重编码穿越测试","identifier":"test_root_flag_single_encode","next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"}]}
```

