# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php with User-Agent injection payloads","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，HTTP 头 User-Agent 注入。动作: 表单固定 email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s，X-Forwarded-For 固定 1.2.3.4，User-Agent 取 basicUA、basicUA'、basicUA\" AND '1'='1、basicUA\" AND '1'='2、basicUA' AND SLEEP(3)-- -、basicUA'||(SELECT SLEEP(3))||'、basicUA\") AND SLEEP(3)-- -、basicUA' AND 1=1-- -、basicUA' AND 1=2-- -、basicUA' UNION SELECT 1,2,3,4-- - 共 10 变体，顺序发送。观测: 10 包全部 HTTP/1.1 302 Found，Content-Length 18555，body_size 18568，耗时 5-19ms；UA 中含单引号/双引号/UNION/SLEEP 的载荷均未引起状态码、长度或耗时差异。控制含义: User-Agent 未进入影响响应的 SQL 语句，头部注入通道不成立。","evidence_id":"exploit_ua_header_negative","identifier":"save_ua_header_probe","tool_name":"do_http_request"}
```

