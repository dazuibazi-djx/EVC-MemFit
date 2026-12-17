# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"deferred","reason":"协调员无权执行业务工具（do_http_request/simple_crawler 返回 validation_failed: Coordinator cannot execute this tool），侦察已作为叶任务 recon_surface 写入计划，由 EXEC 阶段执行","refs":["item_id:424","item_id:426"]},{"id":"t2","outcome":"resolved","reason":"create_plan 返回 status=updated，components=[document,tasks]；4 个叶任务含 contract，final_objective=flag_capture 带 content_contains flag{","refs":["item_id:438"]}],"current":"t3","update":[{"id":"t3","text":"提交计划供用户审核（submit_plan）"}]}}
```

