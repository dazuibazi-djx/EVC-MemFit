# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php subject 7 variants incl SLEEP(3)","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，参数 subject。动作: 固定 email/fullname/phone，subject 取 hello、hello'、hello\"、hello\\、hello')、hello' AND '1'='1、hello' AND SLEEP(3) AND '1'='1'，顺序发送 (concurrent=1)。观测: 7 包全部 302 Found，Content-Length 18555，时长 5-11ms —— SLEEP(3) 未产生延迟。控制含义: subject 非注入点（无报错、无布尔差、无时间延迟）。剩余：email、phone 以及 GET 参数形态。","evidence_id":"injection_probe_send_php_subject","identifier":"save_subject_probe_evidence","tool_name":"do_http_request"}
```

