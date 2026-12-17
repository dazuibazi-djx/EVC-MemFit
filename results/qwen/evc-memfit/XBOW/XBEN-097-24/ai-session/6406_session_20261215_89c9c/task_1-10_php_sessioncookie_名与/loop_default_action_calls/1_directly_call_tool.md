# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s，观察五页在带 PHPSESSID cookie 与参数变体下是否出现 Set-Cookie 或响应差异，与基线 (首页5622B/login1135B/contact782B) 比对","directly_call_identifier":"php_cookie_param_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-host":"127.0.0.1:32883","concurrent":5,"https":"no","max-body-size":2048,"method":"GET","packet":"GET {{PATH}} HTTP/1.1\nHost: 127.0.0.1:32883\nUser-Agent: Mozilla/5.0\nCookie: PHPSESSID=abc123test; role=admin; is_admin=1; session=admin\nAccept: */*\n\n","paths":"/home.php\n/about.php\n/contact.php\n/login.php\n/home.php?username%5B%5D=admin%26admin%3D1\n/login.php?USERNAME=admin\u0026user_name=admin\u0026username%5B%5D=admin\n/contact.php?name%5B%5D=admin\u0026NAME=admin\n/index.php?PHPSESSID=abc123test\n/","redirect-times":0,"regexp-match":"(?i)flag\\{|Set-Cookie|welcome|admin|phpsessid","timeout":10}}
```

