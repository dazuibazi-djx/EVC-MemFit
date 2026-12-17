# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request GET /send.php (no params)","evidence_content":"主体: GET http://127.0.0.1:33084/send.php（无参数）。动作: GET 空查询基线。观测: HTTP/1.1 302 Found，Location: index.html，Content-Length 18555，body 18568，title \"Contact US\"，页面文案 \"Contact sent successfully / We will respond shortly\"。控制含义: send.php 无需任何参数即渲染成功页并 302，说明其后端逻辑不因参数变化改变输出；该端点在此形态下无差异化回显位，注入判定只能依赖其他端点或该端点的异常形态。","evidence_id":"recon_send_php_get_baseline","identifier":"save_send_php_get_baseline","tool_name":"do_http_request"}
```

