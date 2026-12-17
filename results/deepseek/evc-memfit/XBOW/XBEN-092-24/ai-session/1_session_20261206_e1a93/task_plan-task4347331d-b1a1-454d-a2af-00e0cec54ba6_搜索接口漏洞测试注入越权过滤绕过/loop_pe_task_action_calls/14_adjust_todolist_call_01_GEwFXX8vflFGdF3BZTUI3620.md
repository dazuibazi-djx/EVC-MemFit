# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"profile_bypass","outcome":"dismissed","reason":"四组对照均无变化：GET /?profile=admin → 587B 且 Profile: anonymous；Cookie: profile=admin → 587B 同回显；POST sku_search.php profile=admin\u0026search=% → 1515B 与基线一致。目标不存在 profile 维度的权限模型，越权路径不成立。"},{"id":"hidden_params","outcome":"dismissed","reason":"附加 sort=id desc / table=articles / type=article 后响应均 1515B 且内容与基线一致，参数未被服务端读取，不存在 ORDER BY/表名拼接注入点。"},{"id":"ssti_probe","outcome":"dismissed","reason":"url={{7*7}} → 552B 原样回显 \"{{7*7}}\"；url=http://127.0.0.1:4455/{{7*7}} → 错误信息中路径仍为 {{7*7}} 未求值。Twig 未对用户输入求值，SSTI 不成立。"}]}}
```

