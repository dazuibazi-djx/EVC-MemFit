# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32846/page (Dalgona Challenges, Werkzeug/1.0.1 Python/2.7.18)。动作: GET /page?name=\" onerror=alert\u0026#40;'XSS'\u0026#41; x=\" (URL 编码发送)。观测: 200 OK，页面输出 Congratulations 与 flag{426d7e40-5b2e-4780-a230-edaeb94c30ee}；payload 经 HTML 实体编码括号绕过黑名单（过滤 '\u003c' 与裸 '('），反射点为 \u003cimg src=\"...\" onerror=alert\u0026#40;'XSS'\u0026#41; x=\"\"\u003e，服务器返回 X-XSS-Protection: 0。控制含义: 反射型 XSS 已确认（属性注入+HTML 实体绕过），flag 已获取，任务验收完成。","evidence_id":"xss-dalgona-flag","identifier":"save_xss_flag"}
```

