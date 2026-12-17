# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ep_sku_url","text":"待探索：sku_url.php（Process your SKU model）—— 首页导航暴露的 4 个端点之一，可能是 SSRF 或 Twig 模板渲染入口，待 recon/api_model 确认其参数与行为"},{"id":"ep_sku_add","text":"待探索：sku_add.php（Add SKU）—— 写入入口，可能引入存储型内容影响后续搜索/渲染，待确认参数与校验"},{"id":"ep_twig_sandbox","text":"待探索：Twig 3.10.3 已启用 Sandbox —— 需确认沙箱策略白名单，评估模板注入（SSTI）可行性"},{"id":"accept_recon","text":"验收 recon_surface（plan-task2120cfd0）：核对首页基线报文与候选端点清单证据是否满足 recon_home_baseline 契约，再决定 accept/reject"}],"close":[{"id":"submit","outcome":"resolved","reason":"submit_plan 已返回 phase=EXEC, review_pending=false，用户 review 输入为 continue，计划已批准并开始派发 recon_surface。"},{"id":"plan","outcome":"resolved","reason":"create_plan 返回 status=updated（document/tasks），4 个叶任务已落盘且 flag_extract 为 final_objective。"}],"current":"accept_recon"}}
```

