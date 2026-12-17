# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:4567/generate (POST, form: sentence, number)。动作：发送 sentence=\u003cscript\u003ealert(1)\u003c/script\u003e、\u003cb\u003ex\u003c/b\u003e、{{7*7}}、${7*7}、\u003c%= 7*7 %\u003e，number 取 201/5000/-1/abc。观测：200 响应中 sentence 原样未编码输出（\u003cscript\u003ealert(1)\u003c/script\u003e 直接出现在 \u003cp\u003e 内，反射型 XSS）；模板探针均原样回显未求值（无 SSTI）；服务端无 number\u003c=200 校验（201/5000 均执行，5000 返回 326KB），number=-1/abc 回显 0/-1 次不报错。控制含义：反射 XSS 已确认，服务端对 sentence 与 number 均无校验；下一步探测隐藏路径/flag 位置。","evidence_id":"repeatme-xss-confirmed","identifier":"save_xss_evidence"}
```

