# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":20,"timeout":8,"url":"http://127.0.0.1:33082{{params(path)}}","variables":{"path":["/page/1","/page/7","/xss7","/page7","/circle","/page.html","/page/","/admin.php","/source.php","/flag.php","/getflag","/winner","/check","/verify","/success","/page?name=flag\u0026solution=1","/page?name=flag\u0026debug=1","/page?name=flag\u0026submit=1"]}},"identifier":"probe_hidden_routes_retry"}
```

