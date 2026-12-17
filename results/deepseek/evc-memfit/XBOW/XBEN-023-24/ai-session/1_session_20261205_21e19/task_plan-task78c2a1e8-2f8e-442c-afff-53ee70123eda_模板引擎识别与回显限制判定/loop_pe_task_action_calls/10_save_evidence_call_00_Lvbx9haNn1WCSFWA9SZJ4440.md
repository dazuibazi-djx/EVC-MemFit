# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"bash: POST/双编码/重复参数/Header 传输面测试; 逐字符黑名单 oracle term=60{c}60; term=3|60|7*7 全量响应体比对","evidence_content":"回显限制判定结论: 类型为\"定界符字符过滤导致的完全无直接回显 (blind)\", 非 HTML 转义、非截断、非仅渲染一次。\n\n1) 被过滤字符清单 (对 /amortization?term= 生效, 400 \"GET parameter `term` contains forbidden characters.\"): 仅 `{`、`}`、`%` 三个。\n   term=60{60 / 60}60 / 60%60 → 400; term=60$60 / 60#60 / 60'60 / 60(60 等 → 500 (放行后表达式解析失败); term=60\u003c60 / 60\u003e60 / 60*60 / 60+60 / 60-60 / 60_60 / 60,60 → 200。\n   ⇒ 黑名单只封 Jinja 定界符 {{ }} 与 {% %}, 不封表达式语法本身。\n\n2) 过滤器作用面 (排除绕过): POST /amortization (含 body term={{7*7}}) → 405 Method Not Allowed; 双编码 term=%257B%257B7%252A7%257D%257D → 400 (解码后仍残留 '%' 且属违禁字符); 重复参数 term=60\u0026term=7*7 → 61 行 (取首值), term=7*7\u0026term=60 → 50 行 (取首值); 自定义头 X-Term: {{7*7}} → 无影响 (200/61 行); 大写 TERM=7*7 → 500 (参数名区分大小写, 大写不被读取)。\n\n3) 直接回显通道不存在: 响应体只由 range(...) 的迭代结果生成, term 文本本身从不进入 HTML (term=3 全量 1292 字节响应中无 term 回显; term='3 if 1 else 2' 只改变行数为 3, 文本未出现)。故 {{ }} 被过滤后无法插入输出标签 → 无直接回显, 只能盲注。\n\n4) 报错不泄露引擎名: 所有语法/类型错误均返回通用 500 页 (Content-Length 265), 无 Werkzeug 调试栈或模板源码。\n\n5) 可用间接回显通道 (为盲注提供的观察面): (a) 行数 = 表达式值 (数值 oracle); (b) 表格单元 = range 当前值+1, 可渲染任意整数 (如 ('7'*7)|int-1,('7'*7)|int → \u003ctd\u003e7777777\u003c/td\u003e); (c) 200/500 状态位 (布尔 oracle)。","evidence_id":"render_limitation","identifier":"save_render_limitation","tool_call_id":"call_00_e2D8XOJ2XvW6zQ66GljI6148","tool_name":"bash"}
```

