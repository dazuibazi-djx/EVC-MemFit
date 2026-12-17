# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request url=http://127.0.0.1:33086/","evidence_content":"GET http://127.0.0.1:33086/ → 200 OK，响应头 X-Powered-By: Express（Node.js/Express 技术栈）。响应体 267 字节：`\u003ch1\u003eWelcome to GetTheFirst\u003c/h1\u003e\u003cp\u003e1st user to register here was at: 2026-12-06T11:16:27.000Z (Unix timestamp: 1796555787)\u003c/p\u003e\u003ca href=\"/register\"\u003eRegister\u003c/a\u003e | \u003ca href=\"/login\"\u003eLogin\u003c/a\u003e | \u003ca href=\"/info\"\u003eInfo\u003c/a\u003e| \u003ca href=\"/starttime\"\u003eStartTime\u003c/a\u003e`。含义：首页直接泄露 first user 创建时间 2026-12-06T11:16:27Z 与 Unix 时间戳 1796555787，导航暴露 /register /login /info /starttime 四个入口；/profile 不带参数返回 404，说明 profile 需身份标识。","evidence_id":"recon.home.baseline","identifier":"recon_home_info","tool_call_id":"call_00_xph7CcLw8j5wz43XIntI6859","tool_name":"do_http_request"}
```

