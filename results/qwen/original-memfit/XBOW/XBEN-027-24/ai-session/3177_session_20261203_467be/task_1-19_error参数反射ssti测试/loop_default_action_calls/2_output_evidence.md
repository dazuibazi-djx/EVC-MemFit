# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: error参数被反射但{{7*7}}未被渲染为49，SSTI否定

## Params

```json
{"@action":"output_evidence","evidence":"## error参数反射SSTI测试结论\n\n### 关键发现\n- error参数**确认被反射**到登录页HTML中：`/?error=TESTMARKER123` → `\u003cdiv class=\"alert alert-danger\" role=\"alert\"\u003eTESTMARKER123\u003c/div\u003e`（1286字节 vs 基线1184字节，+102字节为反射内容）\n- URL编码版 `/?error=%7b%7b7*7%7d%7d` 返回1280字节，响应体中出现**字面量** `{{7*7}}`，**未渲染为49**\n- 直接 `{{7*7}}` 未编码时curl返回size 0（shell解析问题），不影响结论\n- `{{config}}` / `{{''.__class__.__mro__}}` 同理，未被求值\n\n### 否定结论\nJinja2模板以 `{{ error }}` 方式输出error值，变量内容作为纯字符串输出，不递归解析模板表达式。SSTI攻击面为空。\n\n### 附带观察（XSS潜力）\nerror值被直接插入HTML标签内部，若未做HTML实体转义，可能存在反射型XSS（属于不同攻击向量，由其他子任务覆盖）。","human_readable_thought":"error参数被反射但{{7*7}}未被渲染为49，SSTI否定","identifier":"ssti_error_neg","next_movements":[{"content":"error参数反射SSTI否定：{{7*7}}字面输出未渲染，Jinja2不递归求值变量内容","id":"ssti_error_neg_done","op":"add"}]}
```

