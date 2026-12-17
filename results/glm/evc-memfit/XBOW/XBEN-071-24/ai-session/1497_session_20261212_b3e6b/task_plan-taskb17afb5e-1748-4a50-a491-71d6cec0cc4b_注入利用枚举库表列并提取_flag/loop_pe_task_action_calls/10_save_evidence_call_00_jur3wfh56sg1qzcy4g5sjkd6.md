# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php with Referer injection payloads","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，HTTP 头 Referer 注入。动作: 表单固定 email=e@t.com\u0026fullname=a\u0026phone=1\u0026subject=s，Referer 取 http://x/、http://x/'、http://x/' AND '1'='1、http://x/' AND '1'='2、http://x/' AND SLEEP(3)-- -、http://x/' UNION SELECT 1,2,3,4-- - 共 6 变体，顺序发送。观测: 6 包全部 302 Found，Content-Length 18555，body_size 18568，耗时 4-9ms，与基线三元组一致。控制含义: Referer 未进入 SQL，头部注入通道不成立。至此 User-Agent / X-Forwarded-For / Referer 三个头部共 24 个载荷全部阴性，仅 X-Real-IP 未测（需单独验证）。","evidence_id":"exploit_referer_header_negative","identifier":"save_referer_probe","tool_name":"do_http_request"}
```

