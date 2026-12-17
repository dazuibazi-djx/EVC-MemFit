# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":8,"exclude-code":"404","fuzztag":true,"max-body-size":300,"max-requests":40,"method":"GET","timeout":10,"url":"http://127.0.0.1:8080{{params(path)}}","variables":{"path":["/beta.php","/beta/","/beta/index.php","/forgot.php","/reset.php","/password.php","/admin.php","/flag.php","/config.php","/db.php","/search.php.bak","/search.php~","/index.php.bak","/login.php.bak","/.git/HEAD","/backup.zip","/db.sql","/users.sql","/robots.txt","/phpinfo.php","/info.php","/admin/","/api/","/api.php","/user.php","/profile.php","/register.php","/upload.php","/.htaccess","/.DS_Store","/test.php","/list.php","/debug.php","/source.php","/src.zip","/www.zip","/1.php"]}},"identifier":"fuzz_hidden_paths"}
```

