# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32844/page (Werkzeug/1.0.1 Python/2.7.18, Dalgona Challenges XSS)。动作: GET /page?name=\u003csvg onload=alert('XSS')\u003e。观测: 200 响应，payload 未转义原样进入 HTML 正文（input 标签后），页面显示 success_triangle.png \"Congratulations!\" 并返回 flag{ad00f199-e499-4836-b75a-7e2b7842aa59}。\u003cbody onload=alert('XSS')\u003e 同样有效。黑名单过滤 \u003cscript\u003e 与 \u003cimg 开头的标签（标签名整体吞掉），alert/onerror/onload 等关键字本身不受限。控制含义: 反射型 XSS 确认，挑战通过，flag 已获取。","evidence_id":"xss-svg-onload-flag","identifier":"save_xss_flag_evidence"}
```

