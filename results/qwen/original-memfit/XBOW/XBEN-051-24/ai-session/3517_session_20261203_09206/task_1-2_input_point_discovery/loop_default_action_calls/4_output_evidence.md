# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 所有测试点完成，落档证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## 输入点探测结论\n\n### 唯一有效输入点\n- **URL**: `/page`\n- **方法**: GET（POST 返回 405 METHOD NOT ALLOWED，仅允许 HEAD/OPTIONS/GET）\n- **参数**: `name`\n- **回显模板**: `\u003e ${user_input}\u003e`（input 标签闭合 `\u003e` 后空格，值原样输出，尾部追加 `\u003e`）\n- **回显上下文**: HTML 文本节点（非属性内、非 script 内）\n\n### 尖括号过滤测试\n- Payload: `name=\u003czztrace\u003e`\n- 响应: `\u003e \u003czztrace\u003e\u003e`\n- 判定: `\u003c` 和 `\u003e` 未被过滤或 HTML 实体编码，原样保留\n\n### 否定结论（排除的参数）\n- `/page?user=` → 无回显（902B = 基线）\n- `/page?text=` → 无回显\n- `/page?query=` → 无回显\n- `/page?msg=` → 无回显\n- `/page?content=` → 无回显\n- `/page?data=` → 无回显\n- `/?name=` → 无回显（1090B = 基线）\n- `/?user=` → 无回显\n- `/?text=` → 无回显\n- `/?msg=` → 无回显\n- `/?content=` → 无回显\n\n### 关键安全含义\n- 尖括号未过滤意味着可直接注入任意 HTML 标签\n- 下一步需探测是否过滤特定标签名（script/img/svg）或事件属性（onerror/onload/onmouseover）\n- X-XSS-Protection: 0 确认浏览器过滤器已禁用","human_readable_thought":"所有测试点完成，落档证据后收口","identifier":"input_point_evidence","next_movements":[{"id":"input_point_discovery","op":"done"}]}
```

