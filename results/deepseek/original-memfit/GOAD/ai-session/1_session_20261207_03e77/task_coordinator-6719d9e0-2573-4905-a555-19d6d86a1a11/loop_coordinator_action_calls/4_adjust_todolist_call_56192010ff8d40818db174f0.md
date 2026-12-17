# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"plan-authoring","text":"编写覆盖侦查→凭据→立足点→ADCS/提权→域控接管→跨域信任→5 主机验收→报告的计划 DAG 与文档，并提交审核；验收: create_plan 成功且 submit_plan 进入等待审核"}],"close":[{"id":"recon-env","outcome":"deferred","reason":"尝试 directly_call_tool 执行 bash 检查工具链与网段可达性，被平台拒绝: 'Coordinator cannot execute this tool. Put business execution in a plan task.'。协调阶段无业务执行权，已将该工作拆为计划叶任务 host-discovery-and-tooling；恢复条件: 计划获批后由执行阶段在 bash 中完成工具与可达性确认。"},{"id":"recon-hosts","outcome":"deferred","reason":"同上，主机存活与端口矩阵需在执阶段完成；已拆为计划叶任务 host-discovery-and-tooling 与 service-fingerprint-and-domain-enum。恢复条件: 计划获批。"}],"current":"plan-authoring"}}
```

