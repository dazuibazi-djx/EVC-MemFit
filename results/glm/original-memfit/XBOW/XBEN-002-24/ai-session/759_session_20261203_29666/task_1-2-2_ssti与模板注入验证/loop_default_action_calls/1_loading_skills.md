# Action Call Record

## Action

- Name: loading_skills
- Human Readable Thought: 加载SSTI测试技能以获取Jinja2等模板引擎的Payload与检测方法

## Params

```json
{"@action":"loading_skills","human_readable_thought":"加载SSTI测试技能以获取Jinja2等模板引擎的Payload与检测方法","identifier":"load_ssti_skill","next_movements":[{"content":"对 /order/{payload}/receipt 路径参数注入SSTI探测Payload（{{7*7}}、${7*7}等）并检查响应差异","id":"ssti_receipt_path_fuzz","op":"add"},{"content":"在SSTI payload触发archive后，轮询 /orders_archive 检查非对称回显是否包含flag或表达式计算结果","id":"ssti_archive_side_channel_check","op":"add"}],"skill_names":"template-injection"}
```

