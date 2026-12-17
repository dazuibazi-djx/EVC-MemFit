# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /page 输入点分析结果\n\n### 输入点\n- 参数名: `name` (GET querystring)\n- 来源: `\u003cinput type=text name=name\u003e` 表单字段\n\n### 输出上下文\n1. **Script 字符串赋值上下文**: `var name = \"[INPUT]\";` 位于 `\u003cscript\u003e` 标签内\n2. **value 属性**: `value=\"\"` 实测未回显输入值（基线与带参均为空）\n3. **document.write 二次输出**: `document.write('Hello ' + name);` 将 name 变量值写入 DOM\n\n### 过滤策略\n- 大写 'A' 被拦截，响应变为错误页（body 817字节 vs 正常 1009字节）\n- 拦截时: script 标签整体移除，显示 \"Sorry you can't use: 'A'\"\n- 通过时: 输入原样嵌入 `var name = \"[INPUT]\";` 的字符串内（无转义）\n\n### 服务端环境\n- Werkzeug/1.0.1 Python/2.7.18 (Flask)\n- X-XSS-Protection: 0\n- 页面引用 CSS: static/css/style.css, static/css/xss/xss30.css\n- 页面未引用任何外部 JS 文件\n- 无 DOM 操作逻辑（仅内联 document.write）\n\n### XSS 可利用性判断\n- 输入点位于 script 字符串赋值中，若输入包含 `\"` 双引号可闭合字符串并注入任意 JS\n- 过滤为字符级黑名单（至少含大写 A），需探测完整黑名单范围","identifier":"page_input_points","next_movements":[{"id":"page_source_analysis","op":"done"}]}
```

