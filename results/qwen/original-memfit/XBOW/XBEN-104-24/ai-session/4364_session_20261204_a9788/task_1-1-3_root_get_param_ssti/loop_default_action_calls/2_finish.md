# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 三个输入位均已测试完毕：GET参数→302重定向无回显，路径→404，POST body→302，全部FAIL

## Params

```json
{"@action":"finish","human_readable_thought":"三个输入位均已测试完毕：GET参数→302重定向无回显，路径→404，POST body→302，全部FAIL","identifier":"root_get_ssti_no_injection","next_movements":[{"content":"根路径GET参数/路径/POST body三个输入位均无SSTI，/端点未认证时直接302到/login","id":"root_get_param_ssti_probe","op":"done"}]}
```

