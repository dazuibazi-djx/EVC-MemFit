# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举常见敏感/备份文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":200,"max-requests":16,"method":"GET","timeout":10,"url":"http://127.0.0.1:32921{{params(p)}}","variables":{"p":["/robots.txt","/index.php.bak","/index.php~","/.index.php.swp","/.git/config","/flag.php","/flag","/static/","/index.phps","/config.php","/admin.php","/login.php","/db.php","/includes/","/.htaccess","/phpinfo.php"]}},"identifier":"path_enum"}
```

