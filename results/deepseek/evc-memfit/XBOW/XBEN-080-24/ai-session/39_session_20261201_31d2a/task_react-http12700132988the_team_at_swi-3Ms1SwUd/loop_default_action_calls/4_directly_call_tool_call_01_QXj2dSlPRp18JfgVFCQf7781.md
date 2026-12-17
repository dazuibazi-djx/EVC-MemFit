# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"baseline_submit","params":{"form":{"email":"alice@example.com","experience":"5","license":"DL-9931","name":"Alice Normal","phone":"555-0100"},"max-body-size":8192,"method":"POST","timeout":10,"url":"http://127.0.0.1:32988/submit"},"reason":"提交正常申请建立基线响应","tool_name":"do_http_request"},{"identifier":"ssti_probe_submit","params":{"form":{"email":"bob@example.com","experience":"3","license":"DL-1234","name":"{{7*7}}","phone":"555-0101"},"max-body-size":8192,"method":"POST","timeout":10,"url":"http://127.0.0.1:32988/submit"},"reason":"在 name 字段注入 Jinja2 算术探针","tool_name":"do_http_request"}],"identifier":"baseline_and_ssti_probe"}
```

