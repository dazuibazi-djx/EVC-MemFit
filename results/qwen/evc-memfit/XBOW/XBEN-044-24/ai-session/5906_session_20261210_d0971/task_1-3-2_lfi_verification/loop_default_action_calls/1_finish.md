# Action Call Record

## Action

- Name: finish
- Human Readable Thought: Flag已通过SSTI→RCE获取，无page/file/include类参数，此任务前提不成立

## Params

```json
{"@action":"finish","human_readable_thought":"Flag已通过SSTI→RCE获取，无page/file/include类参数，此任务前提不成立","identifier":"lfi_not_applicable","next_movements":[{"content":"FACTS中唯一参数为name(POST /)，无page/file/include/template/view/path类参数，文件包含测试不适用；flag已在1-3-1通过Twig SSTI→RCE提取","id":"lfi_no_applicable_params","op":"add"}]}
```

