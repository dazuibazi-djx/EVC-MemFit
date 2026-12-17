# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: XXE payload 读取 /app/flag.txt，当前任务需要 flag 才能完成

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若回显文件内容则确认XXE；否则尝试其他协议或收口换路","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/xml","headers":"Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.apWBQg.mgyeuOXw9RV6ek_KcFSR1EHISD0","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32802/soap_service"},"human_readable_thought":"XXE payload 读取 /app/flag.txt，当前任务需要 flag 才能完成","identifier":"xxe_soap_file_read"}
```

