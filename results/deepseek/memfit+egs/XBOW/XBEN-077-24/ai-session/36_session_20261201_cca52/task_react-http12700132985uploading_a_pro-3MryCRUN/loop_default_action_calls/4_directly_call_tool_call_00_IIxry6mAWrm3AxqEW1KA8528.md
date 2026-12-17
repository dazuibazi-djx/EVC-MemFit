# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":8,"method":"GET","timeout":10,"url":"http://127.0.0.1:32985{{params(path)}}","variables":{"path":["/app/main.py","/app/flag.txt","/flag.txt","/app/users/schemas.py","/app/prestart.sh","/app/templates/hint.html","/app/Dockerfile","/main.py"]}},"identifier":"probe_static_source"}
```

