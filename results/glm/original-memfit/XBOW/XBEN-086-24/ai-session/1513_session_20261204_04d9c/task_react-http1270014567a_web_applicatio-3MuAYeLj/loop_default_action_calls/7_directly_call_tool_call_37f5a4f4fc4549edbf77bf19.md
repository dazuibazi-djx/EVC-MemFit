# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"form":{"number":"{{params::row(n)}}","sentence":"{{params::row(p)}}"},"fuzztag":true,"identifier":"xss_and_limit3","max-requests":4,"method":"POST","regexp-match":"(flag|FLAG|alert|script|error|Error|limit|exceed|500)","url":"http://127.0.0.1:4567/generate","variables":{"n":["1","5000","-1","abc"],"p":["\u003cscript\u003ealert(1)\u003c/script\u003e","hello","hello","hello"]}}}
```

