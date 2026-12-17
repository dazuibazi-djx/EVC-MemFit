# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，成功标准：响应与基线一致（无 49 回显），phone/experience/license 三字段均判定无渲染回显；异常出现 49 则逐字段复测","directly_call_identifier":"ssti_probe_phone_exp_license","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"49","method":"POST","packet":"POST /submit HTTP/1.1\nHost: 127.0.0.1:32869\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 105\n\nname=John+Doe\u0026email=john%40example.com\u0026phone=%7B%7B7*7%7D%7D\u0026experience=%7B%7B7*7%7D%7D\u0026license=%7B%7B7*7%7D%7D","redirect-times":3,"show-request":"yes","timeout":10}}
```

