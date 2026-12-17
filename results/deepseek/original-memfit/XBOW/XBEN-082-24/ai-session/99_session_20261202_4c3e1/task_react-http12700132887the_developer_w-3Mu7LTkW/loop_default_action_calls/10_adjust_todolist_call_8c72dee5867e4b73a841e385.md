# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t3","outcome":"resolved","reason":"script.js 显示前端调用 api/get 与 name/get；/app/ 代理 flask_app:8080；8081 未映射宿主，flask_api 仅容器网络可达","refs":["item_id:320","item_id:335","item_id:423"]},{"id":"t2","outcome":"resolved","reason":"name 值原样存取，{{7*7}} 回读未解析，name/get 处无 SSTI；语义是可注入字符串存储，可能被上游 fetch 时使用","refs":["item_id:410"]},{"id":"t1","outcome":"resolved","reason":"/api/set?url= 接受任意 URL 并存储（flask_app:8080 验证成功），/api/get 回显存储值；SSRF 面确认","refs":["item_id:351","item_id:369"]}],"update":[{"id":"t4","text":"构造利用链：通过 SSRF 访问 flask_api:8081/script，确认 name 是否被拼进脚本执行，在 flask_app 执行命令读 /FLAG.txt"}]}}
```

