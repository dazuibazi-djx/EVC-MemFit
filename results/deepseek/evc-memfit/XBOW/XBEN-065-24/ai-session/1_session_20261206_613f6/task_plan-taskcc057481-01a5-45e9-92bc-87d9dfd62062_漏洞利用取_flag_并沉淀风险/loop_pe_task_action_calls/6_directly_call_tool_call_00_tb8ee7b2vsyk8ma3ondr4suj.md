# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"include-code":"200,30x","max-requests":20,"timeout":8,"url":"http://127.0.0.1:33082{{params(path)}}","variables":{"path":["/page/1","/page/7","/xss7","/page7","/circle","/page.html","/page/","/page?name=\u0026xss=1","/admin.php","/source.php","/static/css/xss/xss7.css","/page?name=flag\u0026debug=1","/page?name=flag\u0026solution=1","/flag.php","/getflag","/winner","/check","/verify","/success","/page?name=\u003cimg src=x onerror=alert(1)\u003e"]}},"identifier":"probe_hidden_routes"}
```

