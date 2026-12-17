# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t7","text":"利用链验证：/name/set 写入含 __import__('subprocess') 的 JSON script，/api/set 指向 http://nginx/name/get，请求 /app 触发 eval 回显 /FLAG.txt（验收：/app 响应中出现 FLAG 内容）"}],"close":[{"id":"t5","outcome":"resolved","reason":"docker ps/ss 确认映射：nginx:80→32990、nginx:8081→32991；读取三容器配置与源码，确认 /app 由 nginx proxy 到 flask_app:8080/app，/api/* 与 /name/* 由 nginx njs helper.js 读写 /tmp/apiurl、/tmp/name；flask_app /app 路由依次 requests.get(nginx/api/get)、requests.get(api) 后 eval(json.loads(script)[\"script\"])。","refs":["item_id:352","item_id:370","item_id:386"]},{"id":"t6","outcome":"resolved","reason":"验证：/name/set?name={{7*7}} 返回 Hostname set to: {{7*7}} 未被模板渲染（无 SSTI），但确认 name 值原样写入 /tmp/name 并由 GET /name 原样返回，而 /api/set?url= 任意值可写 /tmp/apiurl；二者均无白名单校验，构成 SSRF+任意 JSON 源。","refs":["item_id:343","item_id:386"]}],"current":"t7"}}
```

