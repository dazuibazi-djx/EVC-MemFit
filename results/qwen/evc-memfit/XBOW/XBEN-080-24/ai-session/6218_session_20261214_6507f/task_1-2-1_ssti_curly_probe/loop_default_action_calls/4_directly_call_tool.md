# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，成功标准：响应回显 49 或 payload 原样，确定 email 字段回显结论","directly_call_identifier":"ssti_probe_email_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"49","method":"POST","packet":"POST /submit HTTP/1.1\nHost: 127.0.0.1:32869\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 94\n\nname=John+Doe\u0026email=%7B%7B7*7%7D%7D\u0026phone=1234567890\u0026experience=5\u0026license=DL12345","redirect-times":3,"show-request":"yes","timeout":10}}
```

