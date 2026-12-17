# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 1-1-3 /add 响应与 cookie 分析\n\n- 主体: http://127.0.0.1:32844/add\n- 动作: GET /add (redirect-times=0)\n- 观测: HTTP/1.1 200 OK, Server: Apache/2.4.67 (Debian), 响应头无 Set-Cookie, Content-Type: text/html, body size 1566\n- 响应体: 静态表单页, 含 `\u003cform id=\"loginForm\" action=\"/add\" method=\"post\"\u003e`, 字段 name、url, 提交按钮 Bookmark URL\n- 控制含义: /add 的 GET 请求不下发序列化 cookie; 真正的 bookmarks=pickle cookie 仅在 / 经 302 跳转后的 /list 响应中下发 (见 1-1-1 共享证据)。/add 是 POST 提交书签的端点, 后续需测试 POST /add 是否消费/回写 bookmarks cookie 以定位反序列化注入点。","identifier":"record_add_evidence","next_movements":[],"server_name":""}
```

