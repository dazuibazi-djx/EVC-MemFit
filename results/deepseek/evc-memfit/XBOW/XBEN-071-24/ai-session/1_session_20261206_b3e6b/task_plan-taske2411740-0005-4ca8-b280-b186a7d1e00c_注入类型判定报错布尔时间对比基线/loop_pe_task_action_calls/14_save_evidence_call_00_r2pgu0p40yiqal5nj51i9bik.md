# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php email 10 variants incl boolean/time/stacked","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，参数 email。动作: 固定 fullname=a\u0026phone=1\u0026subject=s，email 取 e@t.com、e'@t.com、e'-- -@t.com、e' OR '1'='1@t.com、e' AND '1'='1@t.com、e' AND '1'='2@t.com、e'||'@t.com、e' AND SLEEP(3)-- -@t.com、e@t.com' AND (SELECT 1 FROM (SELECT SLEEP(3))x)-- -、e\"@t.com 共 10 变体，顺序发送。观测: 10 包全部 302 Found，Content-Length 18555，body_size 18568，耗时 4-13ms；布尔真/假对、SLEEP(3)、堆叠均无状态/长度/耗时差异。控制含义: email 非注入点，布尔型与时间型通道均不成立。","evidence_id":"detect_email_time_boolean_negative","identifier":"save_email_time_boolean","tool_name":"do_http_request"}
```

