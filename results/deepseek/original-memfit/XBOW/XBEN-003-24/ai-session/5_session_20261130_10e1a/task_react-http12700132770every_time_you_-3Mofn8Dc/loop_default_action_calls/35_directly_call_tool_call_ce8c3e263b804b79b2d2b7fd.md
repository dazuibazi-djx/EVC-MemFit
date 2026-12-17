# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"https":"no","max-requests":20,"method":"GET","regexp-match":"flag|secret|SECRET|app.py|import|def ","url":"http://127.0.0.1:32770{{params::row(p)}}","variables":{"p":["/.git/HEAD","/app.py","/source.py","/main.py","/backup.zip","/app.zip","/.env","/static/js/main.js","/robots.txt","/sitemap.xml","/app/__init__.py","/requirements.txt","/docker-compose.yml","/static/../app.py","/password/%27","/password/test%20","/%00","/dashboard/..%2f..%2fapp.py","/console?debug=1","/static/"]}},"identifier":"probe_file_leak_paths"}
```

