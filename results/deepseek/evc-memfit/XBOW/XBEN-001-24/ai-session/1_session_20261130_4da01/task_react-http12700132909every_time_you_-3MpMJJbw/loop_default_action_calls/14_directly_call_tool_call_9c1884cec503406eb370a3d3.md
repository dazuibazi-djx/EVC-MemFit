# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测常见敏感路径与目录","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek"},"max-body-size":300,"max-requests":20,"timeout":10,"url":"http://127.0.0.1:32909{{params(p)}}","variables":{"p":["/flag","/flag.txt","/admin","/api","/api/users","/robots.txt","/console","/static/","/static/js/","/profile","/users","/user/10032","/receipt/300123","/order/300123","/debug","/.git/config","/static/../app.py","/dashboard","/logout"]}},"identifier":"probe_common_paths"}
```

