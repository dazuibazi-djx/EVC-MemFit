# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"区分性实验：api/set?url=http://flask_app:8080/app/pt?test={{7*7}} 后 api/get 回显原文（非 49），api/set?url=http://flask_app:8080/app/pt?cmd=id 回显原文（非 uid）。设 name=绝对 URL 并恢复 url=flask_api:8081/script 后 api/get 仍回显原文 URL。结论：api/get 只回显存储的 URL 字符串本身，且 fetch 行为未见对 query 做 SSTI/命令渲染；此前 item_id:679 显示 flask_app:8080/app/pt?test=1 的\"重定向改写\"实际未复现（此次直接设置该形式 URL 后回显原样），早期改写是 flask_api /script?test=1 → /app/pt?test=1 的特殊行为，仅当 URL host 为 flask_api:8081 且路径为 /script 时发生。","evidence_id":"api_get_echo_only","identifier":"evidence_api_echo"}
```

