# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用合法test会话请求/profile建立正向对照基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 200 profile page content expected","directly_call_identifier":"profile_valid_session_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6InRlc3QifQ.atZtLg.yFv6rJUPl6Yk8KZnnlj4GenMy4w","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32888/profile"},"human_readable_thought":"用合法test会话请求/profile建立正向对照基线","identifier":"profile_valid_session_baseline","next_movements":[{"content":"完成 /profile 合法test会话基线请求，与篡改Cookie的302拒绝对照","id":"tamper_profile_baseline","op":"doing"}]}
```

