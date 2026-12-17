# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, retry if timeout","directly_call_identifier":"weakpwd_admin_admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=admin","redirect-times":0,"regexp-match":"flag\\{[^}]+\\}|Welcome Admin","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32860/index.php"},"identifier":"weakpwd_admin_admin","next_movements":[{"content":"发送弱口令组合(admin/admin、admin/123456、root/root等)到index.php，对比响应差异完成子任务覆盖","id":"weakpwd_test_cover","op":"add"}],"server_name":""}
```

