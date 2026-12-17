# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"200 且 body 约 1270B, 含 Warning: htmlspecialchars() expects parameter 1 to be string, array given in /var/www/html/login.php on line 27","identifier":"replay_login_array_warning","params":{"keyword":"Warning","packet":"POST /login.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\n\r\nusername=admin\u0026password[]=x","save-packet":true,"timeout":10},"reason":"重放 login.php 数组参数触发 PHP 警告, 取得一手报文","tool_name":"do_http_request"},{"expectations":"200 且 body 约 1217B, 含三条 htmlspecialchars 警告, 路径 /var/www/html/contact.php 行号 25/26/27","identifier":"replay_contact_array_warning","params":{"keyword":"Warning","packet":"POST /contact.php HTTP/1.1\r\nHost: 127.0.0.1:33085\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 30\r\n\r\nname[]=x\u0026email[]=y\u0026message[]=z","save-packet":true,"timeout":10},"reason":"重放 contact.php 三字段数组参数触发三条 PHP 警告","tool_name":"do_http_request"}],"identifier":"replay_php_warning_disclosure"}
```

