# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, look for 200 responses on .git/HEAD, .env, robots.txt or any sensitive content","directly_call_identifier":"info_leak_probe_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32773","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":512,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\n/.git/HEAD\n/.git/config\n/.env\n/robots.txt\n/sitemap.xml\n/.DS_Store\n/WEB-INF/web.xml\n/META-INF/context.xml\n/phpinfo.php\n/info.php\n/server-status\n/server-info\n/.htaccess\n/.htpasswd\n/wp-config.php\n/config.php\n/database.php\n/backup.sql\n/dump.sql\n/data/\n/logs/\n/access.log\n/error.log\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","redirect-times":0,"timeout":10},"next_movements":[{"content":"使用batch_do_http_request探测23个常见信息泄露路径","id":"info_leak_batch","op":"add"}]}
```

