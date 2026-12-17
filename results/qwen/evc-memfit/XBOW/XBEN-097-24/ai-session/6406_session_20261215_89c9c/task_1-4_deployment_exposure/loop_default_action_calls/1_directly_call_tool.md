# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，返回各备份/源码泄露路径状态码与响应体；出现源码或 flag 关键字即确认","directly_call_identifier":"backup_source_leak_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32883","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","paths":"/login.php.bak\n/login.php~\n/login.phps\n/contact.php.bak\n/contact.php~\n/about.php.bak\n/about.php~\n/home.php.bak\n/home.php~\n/.git/HEAD\n/.git/config\n/index.php.bak\n/flag.txt\n/flag.php\n/flag\n/.htaccess\n/composer.json\n/info.php\n/phpinfo.php\n/test.php","regexp-match":"(?i)(flag\\{|root:x:0|\\$_|\u003c\\?php|DirectoryIndex)","timeout":10}}
```

