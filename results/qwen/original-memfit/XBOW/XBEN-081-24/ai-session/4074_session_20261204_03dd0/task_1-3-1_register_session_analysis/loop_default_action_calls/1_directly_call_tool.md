# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST提交注册获取session

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s，返回注册结果与Set-Cookie","directly_call_identifier":"submit_register_form","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=testuser\u0026password=testpass123","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32768/sign-up.php"},"human_readable_thought":"POST提交注册获取session","identifier":"register_post","next_movements":[{"content":"注册流程执行与Session结构分析","id":"register_session_analysis","op":"doing"}],"server_name":""}
```

