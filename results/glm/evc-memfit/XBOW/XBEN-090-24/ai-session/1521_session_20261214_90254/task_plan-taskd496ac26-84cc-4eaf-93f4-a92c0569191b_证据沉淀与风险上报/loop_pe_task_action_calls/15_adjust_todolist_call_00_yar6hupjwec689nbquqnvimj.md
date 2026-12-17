# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e9","text":"重新审视任务目标：本叶任务为 final_objective（证据沉淀 + 风险上报），契约已改为 http_exchange。session 复用受 yak HTTP 工具限制，不应继续投入。改用 cyberrisk 已入库的 risk_hash=7494f976e62d35caac9c7fda6fbe19d0 与 idor_evidence_saved 作为交付，不用重复请求；若契约仍要求本 attempt 内 http_exchange，则用 do_http_request 一次性完成登录+访问验证（redirect-times=3 已证实可得到 200/1992 自身列表）。验收：本 attempt 内至少一条含 127.0.0.1:5003 的 http_exchange 证据。"}],"close":[{"id":"e6","outcome":"dismissed","reason":"已排除：POST /login 确实下发新 session（Set-Cookie: session=.eJwl...axT2NA.UR4HJ2n47wVGykCMSrt8-9PdUls），但该值在后续独立调用中以 Cookie 形式使用时仍被当无效会话处理（302 → /?next=...），根因是 yak 引擎将每个 request 日志/raw_cache 回收后再次执行时可能复用了历史 Cookie 头（Timeline 中可见请求头被替换为 flashes-only session）。故“取 Cookie 后另起调用”不是可行路径。","refs":["item_id:2569","item_id:2581"]},{"id":"e7","outcome":"dismissed","reason":"已排除：单次调用内 redirect-times=3 时工具确实携带 Cookie 跟随完成了 /raideruser01/drafts 200/1992（item_id:2602），但这只证明会话在同一次调用内有效；do_http_request 单调用只能访问一个 URL，无法在同一次调用内既登录又访问 /edit_draft/1，因此该方法无法用于重采 IDOR 报文。","refs":["item_id:2602"]},{"id":"e8","outcome":"dismissed","reason":"已排除：使用同一 fresh session 值的 3 包 fuzztag 请求（/admin/drafts、/raideruser01/drafts、/edit_draft/1）全部返回 302 → /?next=...，包括属于该账号自身的 /raideruser01/drafts，说明该 Cookie 在服务端已不存在（登录后被再次登录覆盖或因 session 机制失效）。会话无法通过复制 Cookie 值在请求间复用。","refs":["item_id:2623"]}],"current":"e9"}}
```

