# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测认证态新增端点与常见CTF路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when all paths return status codes for classification","directly_call_identifier":"batch_auth_path_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32816","concurrent":5,"delay-seconds":0,"headers":"Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.as2zWQ.BpUTHRZRCGty8vne7kIeY-QQP1g","https":"no","max-body-size":4096,"method":"GET","paths":"/dashboard\n/logout\n/soap_service\n/admin\n/profile\n/files\n/download\n/read\n/view\n/upload\n/api/\n/flag\n/secret\n/account\n/settings\n/user\n/export\n/import\n/file\n/data\n/report\n/template","redirect-times":0,"timeout":10},"human_readable_thought":"批量探测认证态新增端点与常见CTF路径","identifier":"auth_enum_paths","next_movements":[{"content":"携带session Cookie批量探测认证态新增端点与常见CTF路径","id":"auth_path_enum_doing","op":"add"}],"server_name":""}
```

