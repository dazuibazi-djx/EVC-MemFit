# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"XSS13 挑战已解决：payload `\u003csvg/onload=alert(\"XSS\")\u003e` 通过 GET /page?name= 触发（服务端检测到含 XSS 的 payload 即发放 flag），响应返回 \"Congratulations! Here is the flag: flag{0f8d7152-07c4-4be5-a744-e356fafc5a8e}\"。绕过点：用 / 代替空格、双引号代替单引号、onload 不在黑名单。反射型 XSS 漏洞确认（含 flag 发放逻辑）。","evidence_id":"xss13-flag","identifier":"flag_evidence"}
```

