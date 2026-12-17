# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"await_recon_review","text":"等待任务1“侦察与回显点分析” attempt=1 结算后审核：核对 homepage_raw、reflect_baseline 两条证据是否满足契约（含 do_http_request 报文、含 127.0.0.1:4567），满足则 accept，随后任务2自动派发。验收：review_task 返回 accept 且任务2开始"}],"close":[{"id":"submit","outcome":"resolved","reason":"submit_plan 返回 completed，phase=EXEC、review_pending=false，用户已批准计划（suggestion=continue），任务 1 已派发执行","refs":["item_id:260","item_id:256"]},{"id":"recon","outcome":"resolved","reason":"子任务 plan-taskcf381b1f 已保存 xss4567_recon_baseline：/generate 的 sentence 参数回显于 \u003cp\u003e 文本节点，首页表单基线已确认"}],"current":"await_recon_review"}}
```

