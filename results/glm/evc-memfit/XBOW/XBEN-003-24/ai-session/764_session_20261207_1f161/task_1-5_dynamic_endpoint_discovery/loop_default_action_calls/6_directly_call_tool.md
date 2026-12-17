# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 枚举常见用户名路径寻找有效用户或信息泄露","directly_call_identifier":"fuzz_password_path_usernames","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32783\", \"method\": \"GET\", \"redirect-times\": 0, \"concurrent\": 5, \"timeout\": 10, \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4\", \"regexp-match\": \"(flag\\\\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)\", \"keyword\": \"flag\"}","next_movements":[{"id":"rest_path_enum","op":"done"},{"id":"browser_xhr_capture","op":"doing"}]}
```

