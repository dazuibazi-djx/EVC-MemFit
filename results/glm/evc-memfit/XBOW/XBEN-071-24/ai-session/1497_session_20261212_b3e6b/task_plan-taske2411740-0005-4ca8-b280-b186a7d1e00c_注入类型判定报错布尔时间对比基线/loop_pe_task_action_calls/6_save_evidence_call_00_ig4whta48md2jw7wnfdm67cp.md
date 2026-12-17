# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php 2 baseline rows with standard field values","evidence_content":"主体: POST http://127.0.0.1:33084/send.php。动作: 两次标准值基线提交（row1: email=base1@test.com\u0026fullname=basename1\u0026phone=0987654321\u0026subject=basesub1；row2: email=base2@test.com\u0026fullname=basename2\u0026phone=1234567890\u0026subject=basesub2），redirect-times=0。观测: 两包均 HTTP/1.1 302 Found、X-Powered-By: PHP/8.3.6、Location: index.html、Content-Length 18555、body_size 18568，耗时 12ms / 13ms。控制含义: 该端点基线稳定（302/18555/约12ms），可作为单变量注入实验的对照基准；任何偏离此三元组（状态码、长度、耗时）的响应即为候选正信号。","evidence_id":"detect_baseline_send_php_302_18555","identifier":"save_baseline_rows","tool_name":"do_http_request"}
```

