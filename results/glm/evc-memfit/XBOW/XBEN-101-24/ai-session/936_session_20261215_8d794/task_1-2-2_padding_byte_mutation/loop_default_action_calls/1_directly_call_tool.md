# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 编写Python脚本对captcha cookie末字节做0x00-0xFF变异并采集响应差分

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 256次请求批量执行","directly_call_identifier":"padding_oracle_byte_mutation","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJjc3JmX3Rva2VuIjoiYWNjZDc4NjI4MTk3MTk2ZmQ4NDE3MTFmZDY5ZDU1NjIwNThhMTA3MiJ9.ahlZAw.1RGjMsoVXECmtl8xEVd8ZgNgY7w","method":"POST","post-params":"csrf_token=ImFjY2Q3ODYyODE5NzE5NmZkODQxNzExZmQ2OWQ1NTYyMDU4YTEwNzIi.ahlZAw.MsE7tR8YGohPsyhMJtZ2rQYRHJU\u0026username=testuser\u0026captcha=AAAA","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32810/"},"human_readable_thought":"编写Python脚本对captcha cookie末字节做0x00-0xFF变异并采集响应差分"}
```

