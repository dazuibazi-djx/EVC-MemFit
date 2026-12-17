# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"宿主可直连容器网络 172.23.0.0/24：172.23.0.2:8080(404 疑似 nginx)、172.23.0.3:8081 与 172.23.0.4:8081 返回 {\"script\": \"'OK ' * 4\"}（flask_api /script 端点），172.23.0.4:8080 是 flask_app（/app/ 404，Flask 404 页）。/script 返回 JSON 格式的 Python 表达式字符串，预期被 flask_app eval 执行——这是 RCE 注入面。","evidence_id":"container_direct_access","identifier":"evidence_container_direct"}
```

