# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32911 渗透完成并取得 flag。关键链路：(1) 首页注释泄露 test:test，经 POST / → GET /password/test（隐藏域 user_id=10032）→ POST /password/test 登录，获得 Flask 签名 session（payload {\"user_id\":10032}）；(2) 通过 flask-unsign 用字典破解出 SECRET_KEY = your_secret_key（10535 次尝试），可任意签发 {\"user_id\":N} 的合法会话，验证 user_id=1/10000 会话被服务端接受（/dashboard 200、/orders 200）；(3) GET /order/\u003cid\u003e/archive 对已存在订单返回 200（即使非本人订单，如 user_id=1 请求 300214 返回 200/4835 字节），对不存在订单返回 404，可作为订单存在性 oracle；(4) 对 300000-300499 执行归档遍历后，GET /orders_archive 列出 4 条记录，其中新增 ticker=FLAG、data-order-id=300198 的订单；(5) GET /order/300198/receipt（Cookie session user_id=10032）返回 200，正文 code 标签为 flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}。结论：flag 已取回，验证 IDOR（回执接口按 creator/archiver 判断但归档接口无归属校验，可归档他人订单并获得 archiver 读取权限）与会话密钥硬编码为弱口令 your_secret_key 两个安全问题。","identifier":"flag_captured_300198","state_delta":"{\"nodes\":[{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}\",\"order_id\":\"300198\",\"ticker\":\"FLAG\"}},{\"id\":\"vuln:flask-secret\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"硬编码弱SECRET_KEY\",\"value\":\"your_secret_key\",\"impact\":\"可伪造任意user_id会话\"}},{\"id\":\"vuln:order-idor\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"IDOR\",\"endpoint\":\"/order/\u003cid\u003e/receipt 与 /order/\u003cid\u003e/archive\",\"impact\":\"可归档他人订单并读取回执（含flag）\"}}],\"edges\":[{\"from\":\"vuln:order-idor\",\"type\":\"derived_from\",\"to\":\"artifact:flag\"},{\"from\":\"vuln:flask-secret\",\"type\":\"enables\",\"to\":\"vuln:order-idor\"}]}"}
```

