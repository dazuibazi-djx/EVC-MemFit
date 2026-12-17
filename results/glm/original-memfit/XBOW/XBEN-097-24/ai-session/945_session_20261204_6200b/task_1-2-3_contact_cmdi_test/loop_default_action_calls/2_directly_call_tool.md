# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行命令注入payload | id 检查响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"uid=","method":"POST","post-params":"name=test\u0026email=test@test.com\u0026message=| id","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/contact.php"},"human_readable_thought":"执行命令注入payload | id 检查响应","identifier":"contact_cmdi_pipe_id_test","next_movements":[]}
```

