# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 重试登录，密码不预编码避免双重URL编码

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when Set-Cookie session issued and redirect to authenticated page","directly_call_identifier":"login_retry_plain_encoding","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"content-type\":\"application/x-www-form-urlencoded\",\"https\":\"auto\",\"method\":\"POST\",\"post-params\":\"username=pentester01\u0026password=Pentest2026!\u0026submit=Login\",\"redirect-times\":0,\"show-request\":\"yes\",\"timeout\":10,\"url\":\"http://127.0.0.1:5003/login\"}","human_readable_thought":"重试登录，密码不预编码避免双重URL编码","identifier":"login_retry_plain_encoding","next_movements":[{"id":"register_login_account","op":"doing"}],"server_name":""}
```

