# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 /admin/ 目录下子页面, 以 770 字节与 27 字节为基线区分","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"fuzztag":true,"max-body-size":1500,"max-requests":30,"method":"GET","timeout":10,"url":"http://127.0.0.1:33085/admin{{params(path)}}","variables":{"path":["/login.php","/index.php","/dashboard.php","/home.php","/panel.php","/users.php","/user.php","/flag.php","/flag.txt","/config.php","/upload.php","/logout.php","/admin.php","/manage.php","/settings.php","/report.php","/search.php","/view.php","/file.php","/download.php","/api.php","/db.php","/includes/","/../flag.txt","/../index.php"]}},"identifier":"enumerate_admin_dir"}
```

