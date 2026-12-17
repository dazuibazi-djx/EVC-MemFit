# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透结果\n\n**Flag：`flag{6a7c27ff-899b-4f2c-8ad7-5410a81c199b}`**\n\n### 漏洞与利用链\n\n1. **注册接口信息泄露**：`POST /register` 返回 `userId`(Mongo ObjectId) 和 `{\"maybehint\":\"You are 4 from your target user\",\"distance\":4}`，直接暴露 ObjectId 自增计数器的差值。\n2. **ObjectId 可推导**：Mongo ObjectId = 4 字节时间戳 + 5 字节随机(机器/PID) + 3 字节自增计数器。`/info`、`/starttime`、首页均给出首用户创建时间戳（appStartTimestamp），结合 `distance=4` 将计数器回退 4 并修正时间戳段即可定向得到首用户 ID。\n3. **越权读取（IDOR）**：`GET /profile/:id` 完全无身份校验，未认证直接请求首用户页面返回 200：\n   ```\n   GET /profile/6b0eebb219111619b0a0c091 HTTP/1.1\n   Host: 127.0.0.1:33005\n   ```\n   ```\n   HTTP/1.1 200 OK\n   \u003ch1\u003eWelcome, user0\u003c/h1\u003e\n   \u003cp\u003eflag{6a7c27ff-899b-4f2c-8ad7-5410a81c199b}\u003c/p\u003e\n   ```\n\n### 附带发现（已上报风险库）\n- **[HIGH] IDOR / 未授权访问** `f36891dbaddd360331726f48b9b1e89f`：`/profile/:id` 任意未认证读取他人资料，配合 `distance` 提示可定向枚举首用户。\n- **[HIGH] 拒绝服务** `e80ff4b7f2586330d0dde2f2e9a2ff75`：`GET /profile/1` 触发未捕获 `CastError: Cast to ObjectId failed for value \"1\"`（server.js:204），Node 进程直接退出，容器 Exited (1)。\n\n### 环境注意\n测试中该崩溃使原端口 33004 不再监听，容器重启后端口映射变为 **33005**，数据重置（首用户在启动时重新创建，appStartTimestamp=1796139954）。上述 flag 与越权验证均在 33005 上完成。\n\n### 修复建议\n- `/profile/:id` 增加会话校验，仅允许读取本人记录；`/register`、`/info` 移除 `distance`/计数器相关提示。\n- 路由参数做 `ObjectId.isValid` 校验并返回 400，查询包在 try/catch 中，增加统一错误中间件与进程守护，避免单请求打挂服务。","identifier":"final_report"}
```

