# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 根路径与登录表单注入测试结果\n\n### 测试矩阵\n| Payload位置 | 表达式 | 状态码 | 响应体长度 | 差异 |\n|---|---|---|---|---|\n| GET /?name={{7*7}} | Jinja2 | 302 | 199 | 无 |\n| GET /?q=${7*7} | Freemarker | 302 | 199 | 无 |\n| POST username={{7*7}} | Jinja2 | 200 | 1900 | 无 |\n| POST username={{config}} | Jinja2对象 | 200 | 1900 | 无 |\n| POST username=${7*7} | Freemarker | 200 | 1900 | 无 |\n| POST username={7*7} | Smarty | 200 | 1900 | 无 |\n| POST username={{'test'}} | Jinja2字符串 | 200 | 1900 | 无(关键!) |\n| POST username={{7*7 (未闭合) | 错误语法 | 200 | 1900 | 无 |\n| POST password={{7*7}} | Jinja2 | 200 | 1900 | 无 |\n| POST Content-Type:json | Jinja2 | 400 | 167 | 无(被拒绝) |\n| POST username=test\u0026password=test | 有效凭据 | 302 | 197 | Location:/home |\n\n### 关键否定结论\n- `{{'test'}}` 应被Jinja2求值为字符串\"test\"，若username字段在认证前被模板评估则应返回302成功；实际返回200失败 → **username字段值不经过模板引擎求值，仅作为字符串参与认证比对**\n- 所有POST响应固定1900字节\"Invalid username or password\"，无论payload内容如何 → 模板渲染结果不包含用户输入的回显\n- GET /仅302重定向，无内容渲染\n\n### 判定\n根路径`/`及登录表单的username/password字段在认证流程中**不是SSTI注入点**。SSTI可能存在于：1) 登录成功后的/home页面渲染；2) 错误消息模板中用户输入被render_template_string处理的位置。需后续子任务进一步验证。","identifier":"root_path_no_ssti","next_movements":[{"content":"访问首页识别模板引擎类型与注入点","id":"ssti_fingerprint_engine","op":"done"}]}
```

