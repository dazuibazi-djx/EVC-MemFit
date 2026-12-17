# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量弱口令POST登录尝试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response contains Set-Cookie: sessionid (login success) or 302 redirect","directly_call_identifier":"post_login_admin_weakpass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K","method":"POST","post-params":"csrfmiddlewaretoken=1zs2gz8mhWsOenayRQDN7G8H5lIfheEDEATGb1lprfA3cW5jivYgG9H8sJYzjExd\u0026username=admin\u0026password=admin","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32795/accounts/login/"},"human_readable_thought":"批量弱口令POST登录尝试"}
```

