# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /send.php email variants; POST /send.php phone variants","evidence_content":"主体: POST http://127.0.0.1:33084/send.php，参数 email 与 phone。动作: 两批各 6 个变体（原值、单引号、双引号、反斜杠、' AND '1'='1、' AND '1'='2），其余字段固定，顺序发送。观测: 两批共 12 包全部 302 Found，Content-Length 18555 / body 18568，时长 4-14ms，完全相同。控制含义: email 与 phone 也非注入点；send.php 四字段（fullname/email/phone/subject）全部无布尔/报错/时间差异，排除该表单为注入入口，需转向其他参数形态（GET query、其他 php 端点）继续侦察。","evidence_id":"injection_probe_send_php_email_phone","identifier":"save_email_phone_probe","tool_name":"do_http_request"}
```

