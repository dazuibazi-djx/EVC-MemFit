# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":400,"max-requests":25,"regexp-match":"FLAG\\{|flag\\{|password|\\$_(GET|POST|COOKIE|SERVER)|eval|system|base64","url":"http://127.0.0.1:32875{{params(path)}}","variables":{"path":["/posts/","/posts/ScriptKiddie.php","/posts/FLAG.php","/posts/flag.php","/FLAG.php","/flag.php","/robots.txt","/.env","/index.php?page=2","/about.php","/contact.php","/static/","/posts/.htaccess","/posts/index.php","/info.php","/phpinfo.php","/admin.php","/login.php","/upload.php","/config.php"]}},"identifier":"explore_other_endpoints_retry"}
```

