# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量测试常见管理员凭证组合，期望发现有效登录响应(success:true或非基线消息)","directly_call_identifier":"admin_login_brute_common_creds","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:5003\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"concurrent\": 5, \"timeout\": 10, \"redirect-times\": 0, \"keyword\": \"success\", \"regexp-match\": \"(success.*true|redirect|dashboard|flag|2fa|verify)\", \"body\": \"username={{USERNAME}}\u0026password={{PASSWORD}}\u0026role=admin\"}","next_movements":[{"id":"admin_login_recon","op":"doing"}]}
```

