# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php with Cookie injection payloads","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，Cookie 头注入。动作: 表单固定 email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s，X-Real-IP 固定 1.2.3.4，Cookie 取 PHPSESSID=abc123、PHPSESSID=abc123'、PHPSESSID=abc' AND '1'='1、PHPSESSID=abc' AND '1'='2、PHPSESSID=abc' AND SLEEP(3)-- -、fullname=a' AND SLEEP(3)-- -、user=a' UNION SELECT 1,2,3,4-- -、a'||(SELECT SLEEP(3))||' 共 8 变体，顺序发送。观测: 8 包全部 302 Found，Content-Length 18555，body_size 18568，耗时 4-18ms，均未偏离基线三元组。控制含义: Cookie 值未进入影响响应的 SQL 语句，Cookie 注入通道不成立。","evidence_id":"exploit_cookie_negative","identifier":"save_cookie_probe","tool_name":"do_http_request"}
```

