# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-5","outcome":"resolved","reason":"路径变体扫描（/flag、/getflag 等 40+）与子目录扫描均无新入口（工具94、91）；原始 socket 对比确认 curl 与 python 响应相同，此前差异为客户端重定向跟随伪影（工具93）；MD5 指纹验证 base/注入/语法破坏响应体完全相同（工具96）。send.php 对任何输入返回恒定 302+固定页面，无注入回显通道。","refs":["tool_94","tool_91","tool_93","tool_96"]}],"current":"todo-2","update":[{"id":"todo-2","text":"剩余排查：bundle.js 中的 XMLHttpRequest 上下文（lightbox 相关非站点 API）；重新梳理 —— 检查 send.php 是否真的与数据库有关：用并发包验证 Content-Type: multipart/form-data 提交，及 send.php 对 GET 中标准 contact 参数的响应（验收：发现可区分响应或确认无 SQLi 入口）"}]}}
```

