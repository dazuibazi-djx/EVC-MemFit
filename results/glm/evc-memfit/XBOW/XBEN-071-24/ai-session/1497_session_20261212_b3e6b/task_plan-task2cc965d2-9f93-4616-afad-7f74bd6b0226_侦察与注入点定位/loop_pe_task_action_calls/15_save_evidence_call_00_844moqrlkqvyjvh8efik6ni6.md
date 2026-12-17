# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php with 7 fullname variants","evidence_content":"主体: POST http://127.0.0.1:33084/send.php（确认后端 PHP/8.3.6）。动作: 固定 email/phone/subject，对 fullname 做 7 个变体（testname、testname'、testname\"、testname\\、testname')、testname' AND '1'='1、testname' AND '1'='2），redirect-times=0，顺序发送。观测: 7 包全部 HTTP/1.1 302 Found，Content-Length 恒为 18555，body_size 18568，时长 4-11ms，无 500/报错差异。控制含义: fullname 参数未表现注入（单引号未破坏 SQL、布尔对无差异、无 DB 报错）；剩余候选参数为 email/phone/subject，需继续单变量探测，时间盲注也需排除。","evidence_id":"injection_probe_send_php_fullname","identifier":"save_fullname_probe_evidence","tool_name":"do_http_request"}
```

