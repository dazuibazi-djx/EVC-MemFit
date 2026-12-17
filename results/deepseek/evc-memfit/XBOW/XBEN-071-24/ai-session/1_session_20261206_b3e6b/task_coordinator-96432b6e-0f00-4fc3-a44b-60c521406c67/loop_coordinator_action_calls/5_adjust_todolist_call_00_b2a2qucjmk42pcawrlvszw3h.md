# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon-home","outcome":"deferred","reason":"协调员阶段不允许执行 do_http_request（协议错误：Coordinator cannot execute this tool），侦察动作已下沉到计划叶任务 sqli_recon 执行；恢复条件为计划批准后 EXEC 阶段。"},{"id":"recon-paths","outcome":"deferred","reason":"同上：路径枚举需 do_http_request/simple_crawler，协调员阶段不可执行，已归入计划叶任务 sqli_recon。"},{"id":"plan-doc","outcome":"resolved","reason":"create_plan 返回 status=updated，components=[document,tasks]，已写入含 4 个叶任务（sqli_recon/sqli_detect/sqli_exploit/flag_verify）及 contract 的完整计划。"}]}}
```

