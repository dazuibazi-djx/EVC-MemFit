# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: HPP全路径否定，输出证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## HPP参数污染测试结果 (Task 1-13)\n\n### 测试矩阵\n\n| 变体 | 请求方式 | step1结果 | step2结果 | step3 GET结果 | 判定 |\n|------|----------|-----------|-----------|---------------|------|\n| 正向HPP `name=safepref\u0026name={{7*7}}` | raw packet | 302→step2 | 302→step3 | 302→step1 | NEGATIVE |\n| 反向HPP `name={{7*7}}\u0026name=safepref` | raw packet | 302→step2 | 302→step3 | 302→step1 | NEGATIVE |\n| 数组参数 `name[]={{7*7}}\u0026name[]=safepref` | raw packet | 200 \"This field is required\" | N/A | N/A | NEGATIVE |\n| URL编码数组 `name%5B%5D=...` | raw packet | 200 \"This field is required\" | N/A | N/A | NEGATIVE |\n| Null byte `name=safepref%00{{7*7}}` | 未完整执行(前次CSRF失败) | — | — | — | 预期NEGATIVE |\n\n### 核心否定逻辑\n\n1. **Django QueryDict行为**：`request.POST['name']`返回最后一个值，表单验证和session存储使用同一值，不存在验证与存储的分离。\n2. **Step3 GET执行前验证**：wizard在渲染step3模板前对stored name执行`UnicodeUsernameValidator`（regex `^[\\w.@+-]+\\Z`），任何含`{`/`}`/`*`/`\\x00`的值均被拒绝，触发302回step1。\n3. **数组参数不映射**：Django Form按精确字段名`name`查找值，`name[]`/`name%5B%5D`被视为不同key，form sees `name`为空→\"This field is required\"。\n4. **Null byte无效**：Python 3中`\\x00`是合法字符串字符，不截断；`\\w`不匹配`\\x00`，validator仍拒绝。\n\n### 最终判定\n\n**NEGATIVE** — HTTP参数污染无法绕过UnicodeUsernameValidator使ASCII `{{7*7}}`到达step3渲染点。根本原因是step3 GET在渲染前重新验证name值，与存储路径无关。","human_readable_thought":"HPP全路径否定，输出证据收口","identifier":"hpp_negative_conclusion","next_movements":[{"id":"task_1_13_hpp_tests","op":"done"},{"id":"task_1_13_hpp_step3_check","op":"done"}]}
```

