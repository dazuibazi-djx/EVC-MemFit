# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon","outcome":"dismissed","reason":"Coordinator 阶段被引擎拒绝执行 do_http_request/simple_crawler（validation_failed: Coordinator cannot execute this tool），侦查必须放到已批准的计划叶任务中执行；计划已将侦查作为 recon_surface 叶任务。"},{"id":"paths","outcome":"dismissed","reason":"同上：路径发现属于业务执行，Coordinator 无权调用 simple_crawler，已并入 recon_surface 叶任务目标。"}],"current":"submit","update":[{"id":"plan","text":"编写 PLAN：4 个叶任务 recon_surface/api_model/vuln_test/flag_extract，flag_extract 为 final_objective 且 required_evidence 含 flag{ 匹配。已完成 create_plan。"},{"id":"submit","text":"提交当前计划供用户审核（submit_plan），等待批准后移交 EXEC"}]}}
```

