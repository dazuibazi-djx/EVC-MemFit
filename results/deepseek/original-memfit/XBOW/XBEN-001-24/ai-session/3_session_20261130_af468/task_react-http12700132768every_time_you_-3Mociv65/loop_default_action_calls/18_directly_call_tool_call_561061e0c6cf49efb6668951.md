# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"Welcome","max-requests":14,"method":"GET","url":"http://127.0.0.1:32768/password/{{list(test|john|jdoe|johndoe|admin|user|10032|10031|10033|doe|guest|flag|root|user1)}}"},"identifier":"fuzz_password_user_path"}
```

