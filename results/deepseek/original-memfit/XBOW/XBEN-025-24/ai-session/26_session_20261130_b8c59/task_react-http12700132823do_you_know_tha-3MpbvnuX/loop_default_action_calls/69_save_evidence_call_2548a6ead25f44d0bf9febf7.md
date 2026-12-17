# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: /accounts/home/ 渲染点。动作: r5 账号 name={{7*7}} 注册并登录，GET /accounts/home/。观测: \u003ch3\u003eWelcome, {{7*7}}!\u003c/h3\u003e 原样输出（未求值为 49），grep '49' 无命中；preferences 页 Name: 显示 email 也原样转义。站点路由仅 register_step1/2/3、login、home、preferences、logout、static；Sell/Buy Art 是禁用链接无真实端点；DEBUG=True 的 404 页泄露 URLconf。控制含义: welcome 输出未经过二次模板求值，目前未确认 SSTI；下一步关注 step2 中的 email 格式或 Django template StringName 渲染（views 可能对 name 做 Template(name).render(Context)）——尝试 {{}} 以外 Django 语法 {% %} 与 {{ }} 组合，以及 email 字段为渲染源的可能性；也检查 premium 下 home 是否有差异。","evidence_id":"artgallery-ssti-not-evaluated","identifier":"ssti_not_evaluated_evidence"}
```

