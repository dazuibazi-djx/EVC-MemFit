# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"区分性实验（宿主出网验证）：api/set?url=http://172.20.0.1:8899/selftest 存储成功，api/get 回显原文，宿主 8899 日志未收到任何来自容器的请求（仅 curl 自测记录）。结论：api/set/api/get 均不发起服务端 fetch，仅存储/回显 URL 字符串；此前 item_id:679 的 flask_app:8080/app/pt?test=1 改写无法复现，应视为偶然误读或非当前链路产物。攻击面重新聚焦：nginx 代理行为（/app/ 前缀剥离与 /script 路径）与 flask_app 内部端点，而非 SSRF fetch。","evidence_id":"no_server_fetch","identifier":"evidence_no_fetch"}
```

