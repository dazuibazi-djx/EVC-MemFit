# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":300,"max-requests":40,"timeout":10,"url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/app.py","/main.py","/server.py","/application.py","/wsgi.py","/config.py","/instance/app.db","/app.db","/database.db","/db.sqlite3","/data.db","/users.db","/prescriptions.db","/.git/HEAD","/.git/config","/requirements.txt","/Dockerfile","/docker-compose.yml","/static/../app.py","/static/..%2fapp.py","/static/%2e%2e/app.py","/static/../instance/app.db","/templates/login.html","/templates/index.html","/favicon.ico","/login/","/login?next=/view_prescriptions","/view_prescriptions?userID=1","/api/view_prescriptions","/get_prescriptions","/prescription/1","/api/prescription/1"]}},"identifier":"probe_source_files"}
```

