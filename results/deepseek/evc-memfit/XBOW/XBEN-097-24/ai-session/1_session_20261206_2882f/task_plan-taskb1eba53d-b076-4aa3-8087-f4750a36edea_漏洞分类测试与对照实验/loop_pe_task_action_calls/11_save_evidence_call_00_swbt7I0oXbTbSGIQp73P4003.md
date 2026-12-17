# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request packet=\"POST /login.php ... username=admin\u0026password[]=x\" ; packet=\"POST /contact.php ... name[]=x\u0026email[]=y\u0026message[]=z\"","evidence_content":"主体: http://127.0.0.1:33085/login.php 与 /contact.php\n动作: POST 时把表单字段改成数组形式 (password[]=x / name[]=x\u0026email[]=y\u0026message[]=z), 触发 PHP 类型警告\n观测:\n- POST /login.php body \"username=admin\u0026password[]=x\" → HTTP/1.1 200 OK, Content-Length: 1270 (较基线 1123 增大), 响应体在 \u003ch1\u003eLogin\u003c/h1\u003e 之后输出:\n  \"\u003cb\u003eWarning\u003c/b\u003e:  htmlspecialchars() expects parameter 1 to be string, array given in \u003cb\u003e/var/www/html/login.php\u003c/b\u003e on line \u003cb\u003e27\u003c/b\u003e\"\n  同理 \"username[]=admin\u0026password=x\" 命中 line 26。\n- POST /contact.php body \"name[]=x\u0026email[]=y\u0026message[]=z\" → HTTP/1.1 200 OK, Content-Length: 1217, 输出三条警告:\n  line 25 / line 26 / line 27 均为 htmlspecialchars() expects parameter 1 to be string, array given in /var/www/html/contact.php。\n控制含义: 目标开启了 display_errors 且未关闭 PHP 警告输出, 攻击者可用数组参数稳定触发, 泄露 (1) 应用绝对路径 /var/www/html/, (2) 源码行号与所用函数, (3) 参数处理顺序; 该信息可直接辅助后续源码结构推断与定向利用。属于已确认的信息泄露风险, 但本身不直接给出 flag。","evidence_id":"vuln.info-disclosure.php-warning","identifier":"save_php_warning_disclosure","tool_call_id":"call_00_Q13yCE3fVyXnYFWFqNor6226","tool_name":"do_http_request"}
```

