# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 向 /soap_service 发送 XXE payload 读取 flag.txt

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when flag file content is echoed in response body","directly_call_identifier":"xxe_read_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/xml","headers":"Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.as2zWQ.BpUTHRZRCGty8vne7kIeY-QQP1g","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/soap_service"},"human_readable_thought":"向 /soap_service 发送 XXE payload 读取 flag.txt","identifier":"xxe_read_flag","next_movements":[{"content":"向 /soap_service 发送 XXE payload 通过 account_id 字段读取 /app/flag.txt","id":"xxe_payload_test","op":"add"}],"server_name":""}
```

