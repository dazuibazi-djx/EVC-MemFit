# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: Task1-8+1-13全部方法穷尽，确认无法触发Django层500

## Params

```json
{"@action":"output_evidence","evidence":"## Django 500 Traceback 触发路径穷尽（Task 1-8 + 1-13 合并）\n\n### 测试方法与结果\n\n| # | 方法 | 来源 | 响应 | 结论 |\n|---|------|------|------|------|\n| 1 | null byte路径 /static/%00test | task 1-8 | 404 | WSGI层处理 |\n| 2 | multipart畸形body POST step1 | task 1-8 | 403 | CSRF拦截 |\n| 3 | Content-Type: application/json POST | task 1-8 | 200 | 表单校验 |\n| 4 | invalid UTF-8路径 /accounts/%c0%80home/ | task 1-8 | 404 | WSGI层处理 |\n| 5 | Transfer-Encoding chunked畸形 | task 1-8 | 200 | WSGIServer优雅处理 |\n| 6 | 超长字段(4000+字符) | task 1-8 | 200 | 表单校验 |\n| 7 | 畸形sessionid cookie (NOTVALIDBASE64) | task 1-13 | 302 | DB session后端，无效cookie静默创建新session |\n| 8 | wizard步骤篡改 /step999/ /step99/ | task 1-13 | 404 | 路由为固定pattern非参数化 |\n\n### 根因分析\n\n三层防御机制使外部无法触发视图函数内未处理异常：\n1. **WSGI层**：WSGIServer/0.2消化所有传输层错误（chunked/null byte/invalid UTF-8）\n2. **Middleware层**：CSRF middleware在视图执行前拦截无效POST；session middleware对无效cookie静默创建新session\n3. **Form Validation层**：Django表单校验捕获所有畸形字段值，返回200错误页而非抛出异常\n\n### 结论\n\nNEGATIVE — 在已穷尽的全部8种方法中，无一能触发包含Python traceback的Django层500错误页。无法通过错误页获取Template()/render_to_string()调用模式或视图函数源码。","human_readable_thought":"Task1-8+1-13全部方法穷尽，确认无法触发Django层500","identifier":"evidence_500_traceback_exhaustive","next_movements":[{"id":"task_1_13_trigger_500_attempts","op":"done"}]}
```

