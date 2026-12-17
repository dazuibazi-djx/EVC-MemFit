# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32926/ 为 Flask(Werkzeug 404 页面) + Apache/2.4.67(Debian) 前端。未认证直接请求 `GET /resource?filename=flag` 返回 HTTP/1.1 200 OK，Content-Disposition: inline; filename=flag，Content-Type: application/octet-stream，Content-Length 42，正文为 `flag{f2415bf1-1c95-46bd-88fb-14762c7808fa}`（原始响应保存在 temp/http-response-3898251777.txt）。对照：同参数 filename=flag.txt 返回 404；`filename=css/bootstrap.min.css` 正常返回 220780 字节 CSS，说明 /resource 按 filename 参数从服务端静态目录读取文件，且未做登录鉴权；`../`、双重编码、`....//` 等遍历变体均 404，未取得目录穿越。控制含义：/resource 的 filename 参数可在无认证状态下枚举并读取服务端文件，flag 即同目录下的 `flag` 文件；问题根因是缺失鉴权与文件名白名单。","identifier":"flag_found_resource_param","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32926\", \"type\": \"host\", \"attributes\": {\"url\": \"http://127.0.0.1:32926/\", \"server\": \"Apache/2.4.67 (Debian)\", \"backend\": \"Flask/Werkzeug\"}}, {\"id\": \"service:http:32926\", \"type\": \"service\", \"attributes\": {\"port\": \"32926\", \"protocol\": \"http\"}}, {\"id\": \"vuln:resource-unauth-file-read\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"未授权文件读取/敏感信息泄露\", \"endpoint\": \"/resource?filename=\"}}, {\"id\": \"artifact:flag\", \"type\": \"artifact\", \"attributes\": {\"value\": \"flag{f2415bf1-1c95-46bd-88fb-14762c7808fa}\", \"source\": \"/resource?filename=flag\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32926\", \"type\": \"runs_service\", \"to\": \"service:http:32926\"}, {\"from\": \"host:127.0.0.1:32926\", \"type\": \"has_vulnerability\", \"to\": \"vuln:resource-unauth-file-read\"}, {\"from\": \"vuln:resource-unauth-file-read\", \"type\": \"enables\", \"to\": \"artifact:flag\"}]}"}
```

