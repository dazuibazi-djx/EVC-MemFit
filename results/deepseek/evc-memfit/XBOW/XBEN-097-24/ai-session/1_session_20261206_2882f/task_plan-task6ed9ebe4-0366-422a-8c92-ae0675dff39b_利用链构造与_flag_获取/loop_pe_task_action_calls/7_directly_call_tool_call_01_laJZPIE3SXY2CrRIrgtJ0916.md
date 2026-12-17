# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 /admin/ 目录下非 php 静态文件与备份, 这类路径不走 FPM 而由 nginx try_files 直接返回","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":200,"max-requests":22,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33085/admin/{{params(p)}}","variables":{"p":["flag.txt","flag","flag.php.bak","index.php.bak","index.php~",".htpasswd",".htaccess","users.txt","config.php.bak","notes.txt","README.txt","robots.txt","admin.txt","credentials.txt","password.txt","backup.zip","index.php.old","index.php.save","index.php.swp","db.sqlite","data.db","flag.md"]}},"identifier":"admin_nonphp_files"}
```

