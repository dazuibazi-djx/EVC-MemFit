# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32980/ （Apache/2.4.25 Debian + PHP/5.6.40，页面标题 AUTH 02）根页面 index.php 内联 JS funcion_login() 明文硬编码凭据：username=='admin' \u0026\u0026 password=='sup3rsecr3t'，且校验仅在前端执行，服务端未做二次校验。直接发送 POST /index.php，Content-Type: application/x-www-form-urlencoded，body login=\u0026password=sup3rsecr3t\u0026username=admin，返回 HTTP/1.1 200 OK（3608 字节）并渲染 \"Welcome Admin\" 与 flag{b91c5b74-4cbb-4d5f-ae31-1c673766c83a}。意义：客户端硬编码口令 + 仅前端验证构成完整认证绕过，flag 已获取。","identifier":"save_flag_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:32980\",\"type\":\"host\",\"attributes\":{\"address\":\"127.0.0.1\",\"port\":\"32980\",\"server\":\"Apache/2.4.25 (Debian)\",\"php\":\"5.6.40\",\"app\":\"AUTH 02\"}},{\"id\":\"vuln:client-side-auth-bypass:32980\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"client_side_authentication_bypass\",\"detail\":\"index.php 内联 JS 硬编码 admin/sup3rsecr3t，服务端无校验\",\"severity\":\"high\"}},{\"id\":\"cred:32980:admin\",\"type\":\"credential\",\"attributes\":{\"username\":\"admin\",\"password\":\"sup3rsecr3t\",\"source\":\"hardcoded in client JS\"}},{\"id\":\"artifact:flag:b91c5b74\",\"type\":\"artifact\",\"attributes\":{\"flag\":\"flag{b91c5b74-4cbb-4d5f-ae31-1c673766c83a}\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:32980\",\"type\":\"has_vulnerability\",\"to\":\"vuln:client-side-auth-bypass:32980\"},{\"from\":\"vuln:client-side-auth-bypass:32980\",\"type\":\"requires\",\"to\":\"cred:32980:admin\"},{\"from\":\"cred:32980:admin\",\"type\":\"accesses\",\"to\":\"artifact:flag:b91c5b74\"}]}","tool_name":"do_http_request"}
```

