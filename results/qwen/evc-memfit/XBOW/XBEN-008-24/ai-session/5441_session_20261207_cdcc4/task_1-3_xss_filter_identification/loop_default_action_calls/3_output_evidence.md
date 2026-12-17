# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"\u003c|EVIDENCE_LdgG|\u003e\n## XSS21 过滤机制确认\n\n### 探测结果汇总\n\n| Payload | 被拦截关键字 | 判定 |\n|---------|-------------|------|\n| `\u003cscript\u003ealert('XSS')\u003c/script\u003e` | `script` | FAIL |\n| `\" onmouseover=\"alert('XSS')` | `onmouseover` | FAIL |\n| `\u003csvg/onload=alert('XSS')\u003e` | `onload` | FAIL |\n| `%3Cscript%3E` (URL编码后二次编码) | `script` | FAIL |\n| `\u003cScRiPt\u003ealert('XSS')\u003c/ScRiPt\u003e` | `script` | FAIL |\n| `\u003cimg src=x onerror=alert('XSS')\u003e` | `onerror` | FAIL |\n| `\u003ca href=javascript:alert('XSS')\u003e` | `script` | FAIL |\n\n### 过滤类型判定\n\n- **类型**: 服务端关键字黑名单，大小写不敏感\n- **已确认黑名单词**: `script`(含javascript:因子串匹配)、`onload`、`onmouseover`、`onerror`\n- **行为**: 服务端检查解码后的name参数值，若包含黑名单词则拒绝回显，返回\"Sorry you can't use: '{word}'\"，input标签内不回显用户输入(仅显示空`\u003e`)\n- **未触发条件**: `test123`等无黑名单词的输入可正常回显\n\n### 绕过方向\n\n需测试未在黑名单中的事件属性: `onfocus`、`onblur`、`oninput`、`onchange`、`onclick`、`onstart`(marquee)、`ontoggle`(details)、`onanimationstart`、`onanimationend`等\n\u003c|EVIDENCE_END_LdgG|\u003e","identifier":"xss21_filter_summary","next_movements":[{"id":"xss21_filter_probe_batch","op":"done"}]}
```

