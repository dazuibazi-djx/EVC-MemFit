# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"区分性实验：/script?url=... query 参数不改变 /script 的重定向目标（回显仍是存储 URL 原文，非 /app/pt 改写形式）；/script 的重定向改写仅当 flask_api 内部 fetch 发生时（item_id:679 的 /script?test=1 → /app/pt?test=1 记录未在此后复现）。当前所有 api/get 回显均为原文，表明 api/get 并不主动 fetch URL——早期 /app/pt?test=1 的\"改写\"证据可能是 api/set 时的瞬时 fetch。下一步：聚焦 api/set 的 fetch 副作用（设置后立即检查 name/get 与 api/get 差异）与 /app/pt 的实际可达性和参数面。","evidence_id":"script_redirect_semantics","identifier":"evidence_script_redirect"}
```

