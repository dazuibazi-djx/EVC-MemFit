# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: POST http://127.0.0.1:33084/send.php（application/x-www-form-urlencoded，redirect-times=0）。动作: 8 组字段组合最小化，FuzzTag 顺序发送：submit=1 / submit=1\u0026message=9 / submit=1\u0026message=9\u0026email=e / submit=1\u0026message=9\u0026email=e\u0026phone=1 / submit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s / submit=1\u0026message=9\u0026email=e\u0026phone=1\u0026subject=s\u0026x=1 / subject=1\u0026message=9\u0026email=e\u0026phone=1 / phone=1\u0026message=9\u0026email=e\u0026subject=s。观测: 前 6 组均 HTTP 200（18680-19282B），响应体首部为 PHP 警告，且警告条数与该组合缺失字段一一对应：submit=1 → 5 条警告（fullname line20、email line21、phone line22、subject line23、message line24）+ substr() Deprecated(line24)；补 message 后 message 警告消失；补 email 后 email 警告消失；补 phone 后 phone 警告消失；补 subject 后仅剩 fullname(line20) 一条警告（18680B）。第 7、8 组（首字段为 subject 或 phone，无 fullname）却为 302/18568B。控制含义: 200 分支的触发条件不是\"缺 fullname\"本身，而是\"缺少 fullname 且首字段不是 subject/phone\"——即 PHP 按 field 顺序校验，遇到首个缺失键即抛 Warning，而当 subject/phone 排首位时走了另一分支（仍 302）。据此还原 send.php 第 20-24 行的取值顺序：fullname(20) → email(21) → phone(22) → subject(23) → message(24, substr 截断)。","identifier":"send_php_field_order_leak","tool_call_id":"call_00_btap4xqaweyjj6st2jc5tjvc","tool_name":"do_http_request"}
```

