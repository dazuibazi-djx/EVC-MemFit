# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","max-body-size":6144,"method":"GET","query":{"solution":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"url":"http://127.0.0.1:32809/page"},"identifier":"get_script_payload"}
```

