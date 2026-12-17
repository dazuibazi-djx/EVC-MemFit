# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSTI触发路径假设\n\nstep3 GET 对非premium用户返回200，且响应含 `alert(\"Hello . Just Now up to 50% OFF \")`。假设视图代码为 `Template(f'alert(\"Hello {session[\"name\"]}...\")').render()`，即session中的name被作为模板源编译。登录时Django默认flush session导致name丢失，显示空。需在登录时保留session中的name key。\n\n## 待验证矩阵\n- 新注册name={{7*7}}，不勾选premium，POST step3完成后立即login\n- login GET页面使用当前csrftoken cookie值作为form token","identifier":"ssti_session_hypothesis","next_movements":[{"content":"完整注册流程：step1(name={{7*7}})→step2→step3(不勾premium)→login→GET step3检查alert中name是否渲染为49","id":"ssti_session_preserve_test","op":"add"}]}
```

