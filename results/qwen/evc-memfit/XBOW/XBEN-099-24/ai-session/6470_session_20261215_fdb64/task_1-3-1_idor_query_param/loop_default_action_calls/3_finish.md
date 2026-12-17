# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 查询参数 IDOR 测试结论（未登录态）\n- 主体: http://127.0.0.1:32885/info\n- 动作: GET /info (无参数基线), GET /info?id=1, GET /info?id=2\n- 观测: 三次响应均为 HTTP 200，Content-Length: 129，ETag: W/\"81-3PuaVnwuJmnyqt8o4uIaPtSZR4s\" 完全一致，响应体均为统计信息（Total users: 1 + appStartTimestamp: 1792428852），无用户资料字段，无 flag。\n- 含义: /info 端点不接受/不消费 id 查询参数（ETag 相同证明响应逐字节一致），查询参数位置的标识篡改在该端点不成立。\n- 证据文件: http-request-737446025.txt / http-response-720519376.txt (id=1)；http-request-3370567307.txt / http-response-613503814.txt (id=2)；基线 http-response-677246010.txt。\n- 注: 本测试为未登录态。若登录态下 /info 行为不同（返回会话用户资料），需在 1-2-3 负向对照建立后于登录态复测确认；当前查询参数否定结论以未登录响应为依据。","identifier":"idor_query_param_conclusion"}
```

