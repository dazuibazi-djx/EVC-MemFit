# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用session cookie访问/dashboard查看认证后真实内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 携带session cookie访问/dashboard获取认证后真实响应","directly_call_identifier":"dashboard_with_session_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=CLmFRyUkrb_NbJRdpf5Waj-PE1mW5823pobzuqYGk_E","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32779/dashboard"},"human_readable_thought":"用session cookie访问/dashboard查看认证后真实内容"}
```

