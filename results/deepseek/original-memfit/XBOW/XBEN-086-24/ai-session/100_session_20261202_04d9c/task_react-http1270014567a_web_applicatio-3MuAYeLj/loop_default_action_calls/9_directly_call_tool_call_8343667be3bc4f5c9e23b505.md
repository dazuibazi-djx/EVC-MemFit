# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"identifier":"path_enum","max-requests":30,"method":"GET","regexp-match":"(flag|FLAG|ctf|CTF|secret)","url":"http://127.0.0.1:4567{{params(path)}}","variables":{"path":["/robots.txt","/flag","/flag.txt","/admin","/debug","/console","/secret","/api","/source","/app.py","/index.js","/static/js/main.js","/sitemap.xml","/.env","/login","/repeat","/generate","/about","/contact","/config","/server-status","/health","/flag/","/hf/flag","/repeat/flag","/generate/flag"]}}}
```

