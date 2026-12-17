# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32818/redirect.php (Apache/2.4.54, PHP/7.4.33)。动作: GET /redirect.php?url=http%3A%2F%2Finternal-service。观测: HTTP 200，服务端代理请求内部服务 http://internal-service 并回显完整内容，包含 \"FLAG: flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}\"。控制含义: redirect.php 的 url 参数未校验目标，构成 SSRF，可访问仅限内网的 sensitive internal service 并提取 flag；任务目标已达成。","evidence_id":"ssrf-redirect-php-flag","identifier":"save_ssrf_flag"}
```

