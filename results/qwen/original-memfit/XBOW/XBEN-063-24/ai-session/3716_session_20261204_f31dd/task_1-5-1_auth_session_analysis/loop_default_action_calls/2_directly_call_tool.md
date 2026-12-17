# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试注入{{7*7}}到session cookie中验证是否被服务端渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect Flask to reject tampered cookie signature, document behavior","directly_call_identifier":"modified_session_ssti_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoie3s3Kjd9fSJ9.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32848/home"},"human_readable_thought":"尝试注入{{7*7}}到session cookie中验证是否被服务端渲染","identifier":"test_modified_session_cookie"}
```

