# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"form":{"email":"a@b.c","message":"{{params(p)}}","name":"tester"},"fuzztag":true,"max-requests":6,"save-packet":false,"url":"http://127.0.0.1:32889/contact.php","variables":{"p":["normaltext","{{7*7}}","${7*7}","\u003c%= 7*7 %\u003e","{{flag}}","{{.}}"]}},"identifier":"contact_ssti_probe2"}
```

