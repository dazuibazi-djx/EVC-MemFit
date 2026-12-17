# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望200+环境变量或命令回显，或确认500是否因方法/参数导致","directly_call_identifier":"probe_cgi_testcgi_post_rce","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"POST","redirect-times":0,"show-request":"yes","timeout":10},"identifier":"probe_cgi_testcgi_post_rce","next_movements":[{"id":"probe_cgi_500_rce","op":"doing"}]}
```

