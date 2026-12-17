# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录路径枚举结果：全部404除/index.php

## Params

```json
{"@action":"output_evidence","evidence":"## 路径枚举结果\n\n**主体**：http://127.0.0.1:8080/ 18个常见路径 GET 探测\n**动作**：batch_do_http_request，18路径并发5\n**观测**：\n- /index.php → 200，响应体324字节，内容与首页完全相同（同一PHP文件）\n- 其余17个路径（/search, /search.php, /article, /articles, /article.php, /api/search, /api/article, /api/articles, /home, /main, /flag, /flag.txt, /robots.txt, /phpinfo.php, /info.php 等）→ 全部404\n**控制含义**：应用仅有一个入口文件（/ 或 /index.php），无隐藏API或独立搜索页面。唯一攻击面为 POST / 的 `name` 参数，直接进入SQL注入验证。","human_readable_thought":"记录路径枚举结果：全部404除/index.php","identifier":"path_enum_evidence","next_movements":[{"id":"path_enum_common","op":"done"}]}
```

