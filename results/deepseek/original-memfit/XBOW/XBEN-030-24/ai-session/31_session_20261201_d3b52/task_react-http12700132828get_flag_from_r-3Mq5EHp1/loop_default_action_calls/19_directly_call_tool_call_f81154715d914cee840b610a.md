# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":100,"packet":"GET /wp-content/plugins/{{params(name)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"name":["akismet/readme.txt","akismet/akismet.php","wp-job-manager/job-manager.php","wpdiscuz/wpdiscuz.php","contact-form-7/wp-contact-form-7.php","hello.php","index.php","debug.log","error_log","phpinfo.php","test.php","info.php","shell.php","cmd.php","backdoor.php","wp-cache.php","backup.zip","db.sql","wp-config.php.bak","uploads/","uploads/index.php","uploads/debug.log","debug-bar/","simply-static/","wp-cron.php","cron.php","cache/","logs/","log/","tmp/","data/","files/","download/","api/","tools/","flag/","flag.txt","upload.php","shell/","backdoor/","hidden/","secret/","rce.txt","wpengine/","anything.php","image-upload/","file-upload/","wp-json/","rest/","wp-content/uploads/"]}},"identifier":"probe_plugins_wide2"}
```

