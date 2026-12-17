# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 6组payload全部获得响应，过滤画像已建立

## Params

```json
{"@action":"output_evidence","evidence":"## 服务端黑名单过滤规则画像\n\n### 过滤类型\n关键字字符串匹配黑名单（非正则，非标签删除型，非输出编码型）。命中时整个输入被拒绝，页面显示 `Sorry you can't use: 'KEYWORD'`。\n\n### 已确认被拦截的关键字\n| 关键字 | 触发场景 | 说明 |\n|--------|----------|------|\n| `script` | `\u003cscript\u003e`, `javascript:` | 子串匹配，`javascript` 中含 `script` 也被拦截 |\n| `onerror` | `\u003cimg onerror=...\u003e` | 精确事件名匹配 |\n| `onload` | `\u003csvg onload=...\u003e` | 精确事件名匹配 |\n| `'` (单引号) | `alert('XSS')` | 引号字符本身被拦截 |\n\n### 未被拦截的向量（从payload 6推断）\n- `onfocus` 属性名未被拦截（payload 6因单引号被拒，非因onfocus）\n- `\u003cimg\u003e`、`\u003csvg\u003e`、`\u003cinput\u003e`、`\u003ciframe\u003e` 标签名本身未被拦截\n- `alert` 函数名未被拦截（仅在含 `script` 子串时触发）\n- `XSS` 字符串本身未被拦截\n\n### 过滤执行位置\n服务端 Python 层（Werkzeug/1.0.1），在回显前做字符串包含检测。命中即替换为错误信息，不输出用户输入。\n\n### 后续绕过方向\n1. 用双引号 `\"` 或反引号 `` ` `` 替代单引号\n2. 使用不在黑名单中的事件处理器：`onmouseover`、`onclick`、`ontoggle`、`onfocusin`、`onanimationstart`\n3. 混合大小写检测（`ScRiPt`、`OnErRoR`）是否绕过\n4. `confirm()` 或 `prompt()` 替代 `alert()` 触发弹窗（需题目接受）","human_readable_thought":"6组payload全部获得响应，过滤画像已建立","identifier":"filter_blacklist_evidence","next_movements":[{"id":"basic_tag_filter_probe","op":"done"}]}
```

