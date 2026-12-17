# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33005（原 33004，容器崩溃重启后端口映射变为 33005）GetTheFirst 应用。步骤：(1) POST /register 返回 userId 与 \"maybehint\":\"You are 4 from your target user\",\"distance\":4，泄露 Mongo ObjectId 计数器差值；(2) 按此推算并请求 GET /profile/6b0eebb219111619b0a0c091，返回 HTTP 200，正文含 \u003ch1\u003eWelcome, user0\u003c/h1\u003e 与 flag{6a7c27ff-899b-4f2c-8ad7-5410a81c199b}。控制含义：/profile/:id 无任何身份校验即可读取任意用户资料（IDOR），结合注册接口泄露的 distance 与可预测的 ObjectId（时间戳+机器/PID+自增计数器）可定向枚举首用户。","identifier":"flag_and_idor","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:33005\",\"type\":\"service\",\"attributes\":{\"app\":\"GetTheFirst (Express + MongoDB)\",\"port\":\"33005\"}},{\"id\":\"vuln:idor-profile\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"IDOR/越权读取\",\"url\":\"/profile/{userId}\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{6a7c27ff-899b-4f2c-8ad7-5410a81c199b}\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:33005\",\"type\":\"has_vulnerability\",\"to\":\"vuln:idor-profile\"},{\"from\":\"vuln:idor-profile\",\"type\":\"enables\",\"to\":\"artifact:flag\"}]}"}
```

