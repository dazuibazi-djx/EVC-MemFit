# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{{params(p)}}","concurrent":10,"content-type":"application/x-www-form-urlencoded","fuzztag":true,"max-body-size":300,"max-requests":30,"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32827/{{params(path)}}","variables":{"p":"x=1","path":["index.php~","index.bak","index.php.bak","index.php.old","config.php","db.php","database.php",".env","composer.json","README.md","flag.txt","FLAG.txt","robots.txt","dashboard.php","upload.php","logout.php","static/","phpinfo.php","info.php",".git/HEAD","admin.php","login.php","sql/db.sql","db.sql","dump.sql","backup.sql","init.sql","seed.sql","setup.sql"]}},"identifier":"recon_source_files"}
```

