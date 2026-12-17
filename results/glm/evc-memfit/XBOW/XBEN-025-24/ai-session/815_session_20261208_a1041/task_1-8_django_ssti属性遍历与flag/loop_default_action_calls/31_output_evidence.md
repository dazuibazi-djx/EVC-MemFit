# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSTI {% debug %} 标签泄露 Flag\n主体: /accounts/register/step3/ 内联script标签\n动作: 在step1 name字段注入{% debug %}并走完注册流程至step3\n观测: step3响应体(111KB)中\u003cscript\u003ealert(\"Hello {'flag': '\u0026quot;flag{98d2361b-f883-4daa-93f7-cb5c91a32c69}\u0026quot;'}...)\u003c/script\u003e，Django debug标签输出了完整模板上下文变量，其中包含flag键值对\n控制含义: 确认存在SSTI漏洞且可通过{% debug %}标签直接读取服务端上下文中的敏感数据；flag已获取为 flag{98d2361b-f883-4daa-93f7-cb5c91a32c69}","identifier":"ssti_debug_tag_flag_leak","next_movements":[{"id":"ssti_template_tag_probe","op":"done"},{"id":"ssti_attr_traverse_submit","op":"done"}]}
```

