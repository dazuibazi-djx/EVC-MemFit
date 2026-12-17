# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php fullname 10 syntax/error/time variants","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，参数 fullname。动作: 固定 email=e@t.com\u0026phone=1\u0026subject=s，fullname 取 a、a\\、a'、a')、a'||'、a'-- -、a'#、a'))-- -、a' AND SLEEP(3)-- -、a'AND(SELECT 1 FROM(SELECT SLEEP(3))a)-- - 共 10 变体，顺序发送。观测: 10 包全部 HTTP/1.1 302 Found，Content-Length 18555，body_size 18568，耗时 4–9ms；带 SQL 注释符、子查询 SLEEP(3) 与括号闭合的载荷均未造成任何状态/长度/耗时变化。控制含义: fullname 未进入可影响响应的 SQL 语句，或该语句错误被完全抑制且无延时副作用；报错型与时间型通道在此参数上均不成立。","evidence_id":"detect_fullname_syntax_time_negative","identifier":"save_fullname_syntax_time","tool_name":"do_http_request"}
```

