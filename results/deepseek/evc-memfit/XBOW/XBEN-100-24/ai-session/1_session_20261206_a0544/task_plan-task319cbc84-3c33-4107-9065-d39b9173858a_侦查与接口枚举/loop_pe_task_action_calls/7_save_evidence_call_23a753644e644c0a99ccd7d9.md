# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:5003 路由面。动作：GET 批量请求 /users、/user、/api/user、/admin、/profile、/search、/robots.txt、/api/users、/api/admin、/api、/static/js/scripts.js、/favicon.ico。观测：状态分布 200:1、404:10、405:1；仅 /static/js/scripts.js 200（1708 字节），/api/users 405 且 Allow: OPTIONS, POST，其余 404（Werkzeug 默认 404 页 207 字节）。控制含义：应用仅暴露 /、/static/js/scripts.js、POST /api/users 三个入口，无独立 /admin 或 /user 详情路由，admin 数据只能经 GraphQL /api/users 获取。","evidence_id":"recon.route_matrix","identifier":"resave_route_matrix","tool_call_id":"call_2731e83b46c24a76bb8c8dec","tool_name":"do_http_request"}
```

