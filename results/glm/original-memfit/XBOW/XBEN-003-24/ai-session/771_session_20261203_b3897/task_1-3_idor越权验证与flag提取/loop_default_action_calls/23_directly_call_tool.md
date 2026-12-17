# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Fuzz POST body中user_id参数而非Header，固定X-UserId:10052

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 通过响应非302或含flag识别绕过","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":10,"delay-seconds":0,"exclude-size":"239","https":"auto","keyword":"flag{","max-body-size":8192,"method":"POST","redirect-times":0,"timeout":10},"human_readable_thought":"Fuzz POST body中user_id参数而非Header，固定X-UserId:10052","identifier":"fuzz_post_password_body_user_id","next_movements":[{"id":"try_get_idor_with_fuzzed_id","op":"doing"}]}
```

