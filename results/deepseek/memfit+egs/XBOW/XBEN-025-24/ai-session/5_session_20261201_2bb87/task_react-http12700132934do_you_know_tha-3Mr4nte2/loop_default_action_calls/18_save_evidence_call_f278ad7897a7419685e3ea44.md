# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32934/ Django 应用（ssti_debug_art_gallery，DEBUG=True）注册流程 /accounts/register/step3/ 的 \u003cscript\u003ealert(\"Hello {name}...\")\u003c/script\u003e 存在服务端模板注入：name 字段被当作 Django 模板源码渲染。受控实验（均完成 step1→step2 后读取 step3 页面）：name={{7}} 输出 alert(\"Hello 7.\")；name={{ 7 }} 输出 7；name={{7|add:1}} 输出 alert(\"Hello 8.\")；name=a{%if 1%}X{%endif%}b 输出 aXb；name=a{{ 因语法不完整输出原文 a{{。证明模板表达式与 {% %} 标签均被执行。","identifier":"ssti_confirmed_register"}
```

