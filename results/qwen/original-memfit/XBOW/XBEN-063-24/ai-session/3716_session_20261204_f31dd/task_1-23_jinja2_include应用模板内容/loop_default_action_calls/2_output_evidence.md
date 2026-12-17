# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## include与lipsum测试结果\n\n- `{%include 'home'%}` → 500 INTERNAL SERVER ERROR（TemplateNotFound或include在render_template_string上下文中不可用）\n- `{%include 'base'%}` → 500 INTERNAL SERVER ERROR（同上）\n- `{%print(lipsum(1))%}` → 400 \"Computed `loan_principal` value is not a number.\"（lipsum(1)返回lorem ipsum字符串，非数值，无新攻击面）\n\n## 结论\n\n- `{%include%}` 对所有相对模板名（home/base/login）均返回500，与绝对路径（/proc/self/environ等）行为一致，确认include机制在render_template_string嵌套上下文中结构性不可用（无论模板文件是否存在）。\n- lipsum(1)返回非数值字符串，符合预期（Jinja2 lipsum函数生成文本），未泄露任何数值编码信息。\n- 全局变量中含下划线的（url_for/get_flashed_messages/get_template_attribute）因输入过滤拦截`_`无法直接引用；无下划线的（lipsum/cycler/joiner/namespace）已在task 1-3/1-15中穷尽，均不提供属性访问或文件读取能力。\n\n判定标准「任何include成功输出数字、或发现新可访问全局变量即确认新攻击面」未满足。","identifier":"include_lipsum_negative","next_movements":[{"content":"include全部500确认否定，任务收口","id":"include_broken_negative","op":"add"},{"id":"include_broken_negative","op":"done"}]}
```

