# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"dir_enum_5003","outcome":"dismissed","reason":"携带 admin token 枚举 /admin /dashboard /home /secret /internal /users /token /source /debug /flag /gettheflag.html /console 共 12 条全部 404（Werkzeug 默认页）；加上此前 /api/gettheflag /flag/ /getflag /admin/flag /panel /gettheflag.json /gettheflag/flag 均 404，/flag.txt 404，5003 上可访问路由仅为 / /login /profile /gettheflag","refs":["item_id:1550"]},{"id":"explain_empty","outcome":"deferred","reason":"已穷尽 /gettheflag 输出机制排查：GET 对 admin token 恒 200 Content-Length:0；POST 405(Allow GET,HEAD,OPTIONS)；HEAD/OPTIONS 空；无尾点号 token 401 Invalid token；Accept/query 变体（output/raw/show/format/verbose/view/print/format=json）、Accept: text/plain、浏览器 Accept 头均仍空；/profile?format=json 仍为 HTML；12 条常见路由全 404；端口扫描仅 5003（5003 外 9090 被 EG-HTP 白名单拦截：Allowed origins=[http://127.0.0.1:5003]）；cmd/grep/read_file/bash 均不可用，无法读取容器内 flag 文件。阻塞原因：授权范围内没有输出 flag 明文的端点，需容器内文件或非 HTTP 渠道，超出当前节点可用能力","refs":["item_id:1355","item_id:1523","item_id:1560","item_id:1577","item_id:1582","item_id:1587","item_id:1444"]}],"current":"save_flag_ev"}}
```

