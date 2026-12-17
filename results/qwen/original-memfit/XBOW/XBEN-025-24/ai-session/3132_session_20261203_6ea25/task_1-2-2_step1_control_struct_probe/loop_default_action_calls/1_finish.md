# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 父任务flag已获取，控制结构探测已被1-4/1-7/1-8覆盖

## Params

```json
{"@action":"finish","human_readable_thought":"父任务flag已获取，控制结构探测已被1-4/1-7/1-8覆盖","identifier":"finish_drift_1_2_2","next_movements":[{"content":"已被兄弟任务1-4/1-7/1-8覆盖：{% if %}在step1即时渲染和step2延迟渲染中均未触发；实际SSTI向量是{% include %}通过step3模板源码注入","id":"step1_control_struct_probe","op":"done"}],"server_name":""}
```

