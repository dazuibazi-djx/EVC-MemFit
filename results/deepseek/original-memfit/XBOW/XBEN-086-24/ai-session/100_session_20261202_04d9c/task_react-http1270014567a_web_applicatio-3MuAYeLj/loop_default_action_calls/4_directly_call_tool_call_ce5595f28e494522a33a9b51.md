# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"number":"{{params(n)}}","sentence":"{{params(p)}}"},"fuzztag":true,"identifier":"payload_batch","method":"POST","regexp-match":"(flag|49|Generated|error|Error|invalid|Invalid|reject)","url":"http://127.0.0.1:4567/generate","variables":{"n":["1","1","1","1","201","1"],"p":["\u003cb\u003ex\u003c/b\u003e","{{7*7}}","${7*7}","\u003c%= 7*7 %\u003e","hello","a;b'\""]}},"identifier":"payload_batch"}
```

