# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon","text":"对 http://127.0.0.1:33068/ 做一轮侦察(首页、响应头、指纹、常见路径), 来源: 用户目标 + HRS 提示; 验收: 得到 Server/框架栈与受限路径清单的具体观测"},{"id":"smuggle","text":"构造 CL.TE/TE.CL/TE.TE 走私判定实验(基线对照, 时序/响应差异), 来源: HRS 提示; 验收: 能区分并确认一种走私类型"},{"id":"exploit","text":"利用已确认的走私路径访问受限资源获取 flag, 来源: 走私确认结果; 验收: 拿到 flag 字符串并给出可复现请求"},{"id":"plan_write","text":"写出完整 PLAN DAG(侦察/smuggling判定/利用取证/风险落档/报告), 每个叶任务带 contract, submit_plan 提交审核; 来源: 用户硬性要求调用 request_plan_and_execution"}],"current":"recon"}}
```

