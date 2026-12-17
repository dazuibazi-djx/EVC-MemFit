# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /about 响应与 cookie 分析\n- 主体: http://127.0.0.1:32844/about\n- 动作: GET /about (redirect-times=0)\n- 观测: HTTP/1.1 200 OK, Server: Apache/2.4.67 (Debian), Content-Type: text/html, body size 1345。响应头无 Set-Cookie 字段。\n- 控制含义: /about 页面不下发任何 cookie，未出现序列化对象特征。结合 1-1-1 发现，序列化 cookie (bookmarks=gARdlC4= Python pickle) 仅在访问 / 经 302 跳转至 /list 后由 /list 响应下发。","identifier":"record_about_evidence","next_movements":[],"server_name":""}
```

