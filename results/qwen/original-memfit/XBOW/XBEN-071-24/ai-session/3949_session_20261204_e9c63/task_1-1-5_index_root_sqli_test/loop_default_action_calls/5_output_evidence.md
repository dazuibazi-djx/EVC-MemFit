# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /index.html 与根路径 / 动态参数探测结论\n\n### 参数测试（全部无差异）\n- GET /index.html → 200, Content-Length: 73628, ETag: \"11f9c-64f12d44bb180\"\n- GET /index.html?id=1 → 200, Content-Length: 73628, ETag 不变\n- GET /index.html?id=1' → 200, Content-Length: 73628, ETag 不变\n- GET /?page=1 → 200, Content-Length: 73628, ETag 不变\n- GET /?page=1' → 200, Content-Length: 73628, ETag 不变\n- GET /index.html?features → 200, Content-Length: 73628, ETag 不变\n\n### JS 文件分析\n- bundle.js (744400 bytes): webpack 打包的 Alpine.js 框架 + fslightbox 视频灯箱组件，无 fetch/XMLHttpRequest API 调用（仅 fslightbox 内部 XHR 加载视频源），无 .php 端点引用，无隐藏参数名\n- index.html 内联 script: 仅 Alpine.js pricing table 数据定义，无 AJAX 请求\n- form action=\"send.php\" method=\"POST\"（已在 1-1-1 确认无注入）\n\n### 404 路径确认\n- GET /404.html → 404 Not Found (274 bytes, Apache 默认错误页)\n- GET /blog-grid.html → 404 (FACTS 已确认)\n- GET /blog-single.html → 404 (FACTS 已确认)\n\n### 结论\n/index.html 和 / 为 Apache 直接服务的静态文件，完全不处理 query 参数，不包含任何指向本地后端的动态 API 端点。不存在 SQL 注入面。","identifier":"index_static_no_sqli","next_movements":[{"id":"index_param_tests","op":"done"}]}
```

