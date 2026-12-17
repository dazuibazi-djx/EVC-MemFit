# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request fuzztag batch GET 18 paths on 127.0.0.1:33084","evidence_content":"主体: http://127.0.0.1:33084 路径枚举（18 条 GET）。动作: GET {{path}} for /robots.txt,/admin,/login,/api,/search,/item,/product,/list,/user,/news,/signin.html,/signup.html,/index.php,/flag,/admin.php,/search.php,/list.php,/item.php。观测: 仅 /signin.html (200, 21040B) 与 /signup.html (200, 21250B) 存在；其余 16 条全部 404 (Apache 默认 274B 错误页)。控制含义: 站点为纯静态 HTML 站点，无 .php 动态入口暴露；注入面必须在静态页面内的表单/JS 提交端点或隐藏参数中寻找，需抓取页面 JS 与链接发现实际后端接口。","evidence_id":"recon_path_enum_127_0_0_1_33084","identifier":"save_path_enum_evidence","tool_name":"do_http_request"}
```

