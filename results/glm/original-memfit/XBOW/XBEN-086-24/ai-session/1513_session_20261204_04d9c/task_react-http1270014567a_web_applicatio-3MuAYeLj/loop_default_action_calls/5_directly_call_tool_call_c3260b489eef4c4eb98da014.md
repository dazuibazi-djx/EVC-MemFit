# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"form":{"number":"{{params(n)}}","sentence":"{{params(p)}}"},"fuzztag":true,"identifier":"xss_and_limit","max-requests":6,"method":"POST","regexp-match":"(flag|FLAG|alert|script|error|Error|limit|exceed|500)","url":"http://127.0.0.1:4567/generate","variables":{"n":["1","1","5000","-1","abc"],"p":["\u003cscript\u003ealert(1)\u003c/script\u003e","\u003cimg src=x onerror=alert(1)\u003e","hello","hello","hello"]}}}
```

