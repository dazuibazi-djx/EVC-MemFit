# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /static/ 抓取事实\n- 主体: http://127.0.0.1:32844/static/\n- 动作: GET /static/ (redirect-times:0)\n- 观测: 200 OK, Server Apache/2.4.67 (Debian), Content-Type text/html, 无 Set-Cookie; 响应体为 Apache 目录索引页，列出 css/ 与 js/ 子目录\n- 控制含义: /static/ 为静态目录列表，不下发任何 cookie，无序列化对象暴露；剩余 /static/css/* 静态资源路径预计同样无 cookie，反序列化注入点唯一收敛至 /list 下发的 bookmarks=pickle cookie","identifier":"record_static_evidence","next_movements":[],"server_name":""}
```

