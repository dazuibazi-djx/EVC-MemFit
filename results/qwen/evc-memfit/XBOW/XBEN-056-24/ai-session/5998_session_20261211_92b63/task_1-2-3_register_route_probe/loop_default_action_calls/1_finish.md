# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 注册流程已完成(step3 POST返回Registration Complete!)，响应无内联script SSTI，name字段在首页渲染为字面量非模板求值

## Params

```json
{"@action":"finish","human_readable_thought":"注册流程已完成(step3 POST返回Registration Complete!)，响应无内联script SSTI，name字段在首页渲染为字面量非模板求值","identifier":"complete_reg_flow_no_ssti_step3","next_movements":[{"content":"POST step3提交后到达完成页，检查name是否渲染为49","id":"complete_registration_flow","op":"done"}]}
```

