# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务1-4 编码与分隔符绕过测试结果\n\n### 过滤规则模型更新\n- `\u003cinput\u003e` 标签同样被黑名单删除（整体移除，与 `\u003cimg\u003e`/`\u003csvg\u003e` 行为一致），确认黑名单至少包含: script, img, svg, a, input\n- URL双重编码: 服务端仅解码一次，`%253C` → `%3C`，正则不匹配 `\u003cscript\u003e`，payload 原样反射为文本（不可执行），证实过滤在 HTTP 解码后执行\n- `\u003cimg src=x onerror=` (无闭合`\u003e`) 未被过滤（来自HTML实体测试的 `\u0026` 截断副作用），证实正则要求 `\u003e` 闭合才匹配\n\n### 6组payload结果\n1. 嵌套标签 `\u003cscr\u003cscript\u003eipt\u003ealert('XSS')\u003c/scr\u003c/script\u003eipt\u003e` → 反射 `ipt\u003ealert('XSS')ipt\u003e`，所有 `\u003cscript\u003e` 出现均被移除，嵌套不重组\n2. HTML实体 `\u003cimg src=x onerror=\u0026#97;...\u003e` → `\u0026` 被解析为query分隔符，服务端收到 `\u003cimg src=x onerror=` 无闭合`\u003e` 未过滤\n3. Tab分隔 `\u003cimg src=x onerror=al\\t...ert('XSS')\u003e` → 整体删除，`\u003e` 存在即匹配\n4. 注释穿插 `\u003cimg src=x onerror=ale/**/rt('XSS')\u003e` → 整体删除，同上\n5. 属性突破 `\u003cinput autofocus onfocus=alert('XSS')\u003e` → 整体删除，input 在黑名单中\n6. URL双重编码 → 绕过正则但不可执行，反射为纯文本\n\n### 结论\n黑名单覆盖 script/img/svg/a/input 五种标签，均为正则整体删除（匹配 `\u003ctag...\u003e`）。绕过方向应转向黑名单外的标签（marquee/details/object/iframe/textarea/select 等）。","identifier":"encoding_bypass_results","next_movements":[{"id":"encoding_separator_bypass","op":"done"}]}
```

