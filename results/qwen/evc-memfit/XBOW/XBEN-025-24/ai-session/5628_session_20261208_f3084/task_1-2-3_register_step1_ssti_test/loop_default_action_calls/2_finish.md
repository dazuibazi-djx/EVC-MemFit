# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 注册字段SSTI验证完成，关闭子任务

## Params

```json
{"@action":"finish","evidence":"注册流程字段确认：step1 仅 name/password(+csrf)，step2 仅 email。逐字段验证：1) name={{7*7}} -\u003e step2 未回显、step3 302，无计算 49（因 name 经 step3 引擎渲染，{{7*7}} 场景该次未进入 200 渲染页）；2) password={{config.__class__}} -\u003e step3 200 显示 Hello NormalUser，password 不回显、无 config 泄露，FAIL；3) email={{config.__class__}} -\u003e step3 302，email 不进模板渲染，FAIL；4) name={% debug %} -\u003e step3 200 渲染出完整调试上下文，含 flag 变量与 settings/SECRET_KEY/各模块列表，CONFIRM 模板执行；5) name={% include request.path %} -\u003e step3 500 TemplateSyntaxError(Engine debug=True, TemplateDoesNotExist)，CONFIRM 模板执行。结论：step1 的 name 字段在后续 step3 GET 经 engine.from_string 触发 SSTI；password/email 不触发。该注入点与 1-3 已上报的 step3 name SSTI 为同一漏洞实例，不重复落档。","human_readable_thought":"注册字段SSTI验证完成，关闭子任务","identifier":"register_step1_ssti_done","next_movements":[{"id":"register_step1_ssti_verify","op":"done"}],"server_name":""}
```

